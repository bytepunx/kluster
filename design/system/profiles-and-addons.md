---
title: Profiles and addons
updated: 2026-12-13
status: active
topics: [kluster-lib]
---

# Profiles and addons

How profiles and addons are composed and ordered: [ADR-0004](../adrs/0004-profiles-compose-addons-installed-in-topological-order.md). What a user sees: [docs/users/index.md](../../docs/users/index.md).

```go
type Addon interface {
    Name() string
    Requires() []string
    Install(ctx context.Context, cluster ClusterHandle) error
    Uninstall(ctx context.Context, cluster ClusterHandle) error
    Ready(ctx context.Context, cluster ClusterHandle) error
}

type Profile interface {
    Name() string
    RequiresProfiles() []string
    Addons() []string
    Configure(ctx context.Context, cluster addon.ClusterHandle, cfg provider.ClusterConfig) error
}

// Optional: a Profile that fills the ClusterConfig fields its caller left unset.
type ConfigDefaulter interface {
    ApplyDefaults(cfg provider.ClusterConfig) provider.ClusterConfig
}
```

`Cluster.Up` resolves the profiles, then applies each one's `ApplyDefaults` in profile order, then validates the `ClusterConfig` with `ClusterConfig.Validate`, all before chart versions are resolved or a cluster is created. A value the caller set is never replaced, and an invalid value, the caller's or a profile's default, fails `kluster up` with nothing created.

An addon's `Install` and a profile's `Configure` must be safe to run again on what an earlier run left, however far it got: a `kluster up` that finishes an incomplete cluster repeats the step the first one stopped in ([ADR-0012](../adrs/0012-kluster-keeps-a-cluster-s-progress-in-the-cluster-in-a-configmap-in-kube-system.md)). `addon.ClearPendingReleases` first removes the Helm release records that run left pending, which Helm refuses to upgrade.

`ClusterHandle` gives addons the REST config, typed and dynamic clients, a REST mapper, the `ClusterConfig`, and `HelmClientFor(namespace)`, which builds a namespace-scoped Helm client because Helm stores release state in the namespace its action config was built for. `ResetRESTMapper` forces discovery to run again: `ApplyManifest` calls it and retries once on a `NoKindMatchError`, so a CRD installed earlier in the same `kluster up` can be applied against. The mapper's own retry does not fire once discovery has succeeded once.

An addon's `Requires()` names every addon its code calls into. `kluster-lib/addon/requires_test.go` enforces it: it parses the addon package and fails when an addon uses Signet without requiring `signet`, or reads `rabbitmq-credentials` without requiring `rabbitmq` ([ADR-0009](../adrs/0009-rabbitmq-is-a-shared-broker-independent-of-signet.md), which refines ADR-0004).

`--addon` takes an addon name or a profile name. The addon registry is checked first; `observability` and `tracing` are profiles used as addon groups.

## Profiles

```mermaid
flowchart LR
    authstar --> signet --> spire
    observability
    tracing
```

| Profile | Requires | Addons | Defaults | `Configure` |
|---------|----------|--------|----------|-------------|
| `spire` | — | `cert-manager`, `spire`, `traefik-tls` | — | Applies the `kluster-workload` `ClusterSPIFFEID`, then runs the SVID probe |
| `signet` | `spire` | `signet` | — | — |
| `authstar` | `signet` | `rabbitmq`, `rabbitmq-topology-operator`, `dex`, `postgres`, `clickhouse` | Postgres preset `small` | RabbitMQ provisioning, then AuthStar's services |
| `observability` | — | `prometheus`, `grafana` | — | — |
| `tracing` | — | `loki`, `tempo` | — | — |

### `spire`

Installs the SPIFFE/SPIRE identity layer only, not Signet ([ADR-0006](../adrs/0006-the-spire-profile-is-identity-only-the-signet-profile-installs-signet-from-its.md)). The `kluster-workload` `ClusterSPIFFEID`, which the `spire` addon applies, issues `spiffe://<trust-domain>/ns/<namespace>/sa/<service-account>` to every pod in every namespace except `kube-system`, `spire-system`, `cert-manager`, `monitoring`, `argocd`, and `dex`. The probe (`addon/probe.go`) runs a pod in `default` with the running agent's image, fetches an X.509 SVID through the CSI-mounted Workload API socket, and checks the SPIFFE ID is under the trust domain ([ADR-0005](../adrs/0005-spire-registration-through-clusterspiffeid-with-real-svid-issuance.md)).

### `signet`

Installs Signet through the `signet` addon below.

### `authstar`

Its `ApplyDefaults` sets `PostgresResourcesPreset` to `small` when the caller left it unset: the chart's `nano` preset times out AuthStar's integration tests. See [`postgres` and `clickhouse`](#postgres-and-clickhouse).

`Configure` runs two steps, in order:

1. **RabbitMQ provisioning.** Applies the Topology Operator resources for the `authstar` vhost, and runs the `rabbitmq-provisioner` Job and its daily rotate CronJob (`0 3 * * *`) for `tower` and `keep`, under a narrowly scoped ServiceAccount that dials Signet's admin Service in-cluster. The Job creates each service's RabbitMQ user through the Topology Operator and pushes its credential into that service's Signet bundle. Delivering RabbitMQ credentials through Signet happens here, in the profile that requires `signet`, never in the `rabbitmq` addon ([ADR-0009](../adrs/0009-rabbitmq-is-a-shared-broker-independent-of-signet.md)).
2. **AuthStar services** (`profile/authstar_services.go`). Deploys `tower`, `keep`, `herald`, `portcullis`, `web`, `chronicle`, `steward`, and `lookout` from `bytepunx/authstar-<name>:latest`, ported from `bytepunx/authstar-integration`. It creates one ServiceAccount per service so the SPIFFE ID template resolves, runs a Postgres and ClickHouse init Job, seeds each Signet-wired service's secrets and config bundle, and grants the cross-service Signet write policies AuthStar's ADR 0103 needs. Services authenticate their Signet writes with their own SVIDs, not admin tokens. The operator bearer tokens for `tower` and `herald` are written to `<user-config-dir>/kluster/<cluster>-authstar-tokens.yaml`, and `kluster up` prints the path.

Known simplification: the five services that use RabbitMQ share the broker's bootstrap credential, read from the `rabbitmq` addon's `rabbitmq-credentials` Secret (`readRabbitMQAMQPURL`), because the provisioner image writes per-service credentials to the wrong Signet path.

## Addons

| Addon | Requires | Source | Namespace |
|-------|----------|--------|-----------|
| `cert-manager` | — | `jetstack/cert-manager` | `cert-manager` |
| `spire` | `cert-manager` | `spire-crds`, then `spire`, from `https://spiffe.github.io/helm-charts-hardened/` | `spire-system` |
| `traefik-tls` | `cert-manager` | k3s-bundled Traefik, configured in place | `kube-system` |
| `signet` | `spire` | `oci://ghcr.io/bytepunx/charts/signet`, unpinned | `signet` |
| `rabbitmq` | — | `bitnami/rabbitmq`, image `bitnamilegacy/rabbitmq` | `rabbitmq` |
| `rabbitmq-topology-operator` | `cert-manager`, `rabbitmq` | GitHub release manifest, `rabbitmq/messaging-topology-operator` | `rabbitmq-system` |
| `dex` | `traefik-tls` | `dex/dex` | `dex` |
| `postgres` | — | `bitnami/postgresql` | `postgres` |
| `clickhouse` | — | `bitnami/clickhouse` | `clickhouse` |
| `argocd` | `traefik-tls` | `argo/argo-cd` | `argocd` |
| `prometheus` | — | `prometheus-community/prometheus` | `monitoring` |
| `grafana` | `prometheus` | `grafana/grafana` | `monitoring` |
| `loki` | — | `grafana/loki` | `monitoring` |
| `tempo` | — | `grafana/tempo` | `monitoring` |

### `cert-manager`

Installs the chart with its CRDs and waits for the webhook before `Ready` returns.

### `spire`

Installs two Helm releases in `spire-system` from SPIFFE's maintained repository, `https://spiffe.github.io/helm-charts-hardened/` ([ADR-0008](../adrs/0008-spire-is-installed-from-spiffe-s-hardened-charts-spire-crds-then-spire-pinned.md)): `spire-crds`, the SPIRE CRDs, then `spire`. `Uninstall` removes them in reverse; the CRDs stay, as the chart marks them `keep`.

`spire` brings SPIRE Server (StatefulSet `spire-server`), Agent (DaemonSet `spire-agent`, health on port 9982), Controller Manager, and the SPIFFE CSI driver. Attestation is Kubernetes Service Account Token. kluster's values:

- set `global.spire.trustDomain` and `global.spire.clusterName` (the kluster cluster's name);
- keep the chart's single-namespace layout (`global.spire.recommendations` off);
- set the Controller Manager's `watchClassless: true`, so it reconciles `kluster-workload`, which has no `className`;
- turn off the chart's own `ClusterSPIFFEID`s (`default`, `oidc-discovery-provider`, `test-keys`), so `kluster-workload` is the only workload identity and the release holds none the Controller Manager's webhook would reject before its pod is up;
- turn off the OIDC discovery provider and the install, upgrade, and delete hooks.

`Install` then applies the `kluster-workload` `ClusterSPIFFEID` described under the `spire` profile, retrying for up to two minutes while the Controller Manager's webhook has no endpoints. It is applied here rather than in the profile's `Configure` because every addon's `Install` and `Ready` run before any profile's `Configure`, and the `signet` addon's `Ready` needs signetd to hold its SVID.

The agent's Workload API socket on the node is `/run/spire/agent-sockets/spire-agent.sock`, observed on `spire` 0.31.1; the agent sees that folder as `/tmp/spire-agent/public`.

### `traefik-tls`

Patches the k3s-managed Traefik HelmChart for the cert-manager integration, creates the self-signed `kluster-selfsigned` issuer and a `Certificate` in `kube-system`, and points Traefik's default TLS store at its Secret. No second ingress controller is installed.

### `signet`

`Install`:

1. Ensure the `signet` namespace.
2. Create the `signet-master-key` Secret if it is absent: 32 bytes from `crypto/rand` under `master.key`. It is never overwritten, because a new key would orphan every secret encrypted under the old one.
3. Generate a fresh audit-chain key, 32 random bytes, hex-encoded.
4. Install or upgrade the chart with `cockroachdb.enabled: true`, auto-unseal from that Secret, and two overrides the charts disagree on: `spire.socketHostPath: /run/spire/agent-sockets` and `signet.spireSocket: unix:///run/spire/sockets/spire-agent.sock`. Both are still needed with the hardened SPIRE charts: Signet's chart defaults to `/run/spire/sockets` and `agent.sock`.

`Ready` waits for the Deployment, then requires signetd's unseal confirmation in its log, because the readiness probe is a bare TCP check. `Uninstall` removes the Helm release only.

### Signet admin client

`addon/signet_admin.go` lets kluster act as Signet's operator from the host. It mints a short-lived token for Signet's `signet-admin` ServiceAccount through the TokenRequest API, grants it the admin RBAC Signet's chart leaves to the operator, port-forwards to the admin gRPC listener with client-go's SPDY tooling, and pushes SOPS-encrypted bundles through `SyncBundle`, the RPC behind `signet bundle push`. It also creates access policies idempotently. kluster dials through a port-forward because in-cluster DNS names do not resolve from the host.

### `rabbitmq`

A plain, shared broker: single node with the management UI, running `bitnamilegacy/rabbitmq:4.1.3-debian-12-r1`. It calls nothing in Signet and requires no other addon, so `--addon rabbitmq` works on any profile, such as `kluster up --profile spire --addon rabbitmq` ([ADR-0009](../adrs/0009-rabbitmq-is-a-shared-broker-independent-of-signet.md)).

`Install` generates a new random username and password on every `kluster up`, bakes them into the chart's `auth` values, and writes them to the Secret `rabbitmq-credentials` in the `rabbitmq` namespace, for other profiles and projects to read:

| Key | Value |
|-----|-------|
| `username` | The bootstrap username, `rmq-<hex>` |
| `password` | The bootstrap password |
| `host` | `rabbitmq.rabbitmq.svc.cluster.local` |
| `amqp-uri` | `amqp://<username>:<password>@<host>:5672/`, the default vhost |
| `management-uri` | `http://<host>:15672` |

`Ready` waits for the StatefulSet's pod to be ready. The addon gives the chart its own readiness probe: on first boot the image starts the broker to set its password, stops it, and starts it again, and the chart's probe passes on that first start, so the pod would count as ready just before its broker goes down. The addon's probe fails while that setup runs.

### `rabbitmq-topology-operator`

The upstream Messaging Topology Operator, applied from its `-with-certmanager` release manifest by server-side apply, not Helm. It manages the existing Bitnami RabbitMQ through a `connectionSecret`: its `Install` first creates `rabbitmq-topology-operator-connection` in the `rabbitmq` namespace from `rabbitmq-credentials`, with the label the operator's webhook requires. It also installs the `RabbitmqCluster` CRD definition from `rabbitmq/cluster-operator`, without that operator's controller, because the Topology Operator will not start without the CRD.

### `postgres` and `clickhouse`

Single-node Bitnami instances: Postgres for `tower`, `keep`, and `herald`; ClickHouse for `chronicle`.

Postgres is sized by `ClusterConfig.PostgresResourcesPreset`, set by `kluster up --postgres-preset` or the `postgres-preset` key of `kluster.yaml`. The addon renders it as the chart's `primary.resourcesPreset`. Unset, it renders nothing, and the chart's own `nano` applies, unless a profile's defaults set it: `authstar` sets `small`. `ClusterConfig.Validate` accepts `nano`, `micro`, `small`, `medium`, `large`, `xlarge`, `2xlarge`, and `none`, the list in `provider.PostgresResourcesPresets`, and refuses anything else before a cluster is created. The user-facing table is in [docs/users/index.md](../../docs/users/index.md#postgres-sizing).

### `dex`

In-cluster OIDC provider exposed through a Traefik IngressRoute with TLS, with in-memory storage, a static `authstar` client, and static users.

The addon builds the chart's values from `ClusterConfig.Dex` in `addon/dex.go`, by marshalling Go structs, not by templating text. `kluster up` fills `ClusterConfig.Dex` from the `dex:` block of `kluster.yaml`, and no flag sets it, following [ADR-0002](../adrs/0002-kluster-lib-holds-all-automation-the-cli-is-a-thin-shell.md):

- `Dex.RedirectURIs` are added to the `authstar` client after its defaults, `http://localhost:8080/auth/callback` and `http://localhost:3000/callback`, leaving out repeats.
- `Dex.StaticUsers` are added after the default user, `admin@example.com`, whose hash is bcrypt of `password`. A user given `Password` is hashed with bcrypt at each install, so the stored hash changes from run to run. A user given `Hash` keeps it as given. A missing username is the email's local part. A missing user ID is a version 5 UUID laid out from the SHA-1 of the lower-cased email, so it is the same on every run.

`ClusterConfig.Validate` refuses, before a cluster is created, a redirect URI that is not absolute, a user with no email, a repeated email or `admin@example.com`, a user with neither or both of hash and password, and a hash that is not a 60-character bcrypt hash. The cluster's state marker records the Dex settings as `kluster.yaml` gives them, passwords included, not their hashes, so a resumed `kluster up` compares them stably ([ADR-0012](../adrs/0012-kluster-keeps-a-cluster-s-progress-in-the-cluster-in-a-configmap-in-kube-system.md)). The user-facing keys are in [docs/users/index.md](../../docs/users/index.md#dex-settings).

### `argocd`

UI at `argocd.<trust-domain>`. The admin password is bcrypt-hashed at install.

## Chart-version pinning

`kluster-lib/versions/` resolves every catalog entry to a version and saves them to `~/.config/kluster/chart-versions.yaml` (mode `0600` in a `0700` directory) the first time `kluster up` finds no file. Later runs reuse the file. `kluster charts update` fetches again.

`Ensure`, which `kluster up` calls before it creates a cluster, never lets through a SPIRE chart the `spire` addon's values and readiness check do not support. A `spire` pin older than 0.31.1, or a `spire-crds` pin older than 0.6.1, is raised to that version, as is one that is absent or not a version. `Ensure` saves the file, says on stderr what changed, and leaves every other pin as it was. A change to the addon that needs a newer chart raises `oldestSpire` and `oldestSpireCRDs` in `kluster-lib/versions/versions.go`.

| Source | How the version is found | Entries |
|--------|--------------------------|---------|
| Helm repository | The repository's `index.yaml` | Every Helm-chart addon above |
| GitHub release | The repository's latest release | `rabbitmq-topology-operator`, `rabbitmq-cluster-operator-crds` |
| Not pinned | — | `signet`, whose OCI registry serves no `index.yaml`; it resolves to the latest chart at install |
