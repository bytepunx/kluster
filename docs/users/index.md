---
title: Users guide
updated: 2026-12-13
status: active
---

# kluster for users

kluster creates disposable Kubernetes clusters with a named profile installed: SPIFFE/SPIRE workload identity, [Signet](https://github.com/bytepunx/signet), or the full [AuthStar](https://github.com/bytepunx/authstar) stack. Installation and prerequisites are in the [README](../../README.md#installation).

## Local development (k3d)

k3d runs k3s inside Docker with no VM layer. It starts in seconds and is the default provider.

```bash
# Bring up SPIFFE/SPIRE workload identity (a prerequisite for Signet)
kluster up --profile spire --name dev-spire

# Switch your local kubectl to the new cluster
kluster use dev-spire

# Check what's running
kluster status

# Tear it down when you're done
kluster down --name dev-spire
```

With optional addons:

```bash
kluster up --profile authstar --addon observability --addon tracing --name dev-authstar
```

---

## Project config file

Add a `kluster.yaml` to your project root and you never need to remember flags again:

```yaml
# kluster.yaml
name: dev-spire
profile: spire
provider: k3d
trust-domain: dev.cluster.local
addons:
  - observability
# Postgres sizing, for profiles that install it; see "Postgres sizing" below
postgres-preset: small
# Dex settings, for profiles that install Dex; see "Dex settings" below
dex:
  redirect-uris:
    - https://app.example.test/auth/callback
  static-users:
    - email: smoke@example.test
      password: smoke-password
```

With this file in place, `kluster up`, `kluster down`, and `kluster use` all work without arguments. CLI flags always override the file.

kluster searches for the config file in this order:

1. Path given by `--config`
2. `./kluster.yaml` (current working directory)
3. `$XDG_CONFIG_HOME/kluster/kluster.yaml` (user-level defaults)

---

## CI (kind)

kind runs standard upstream Kubernetes inside Docker. Pass `--provider kind` to every command — it must match the provider used to create the cluster.

**Host state note:** kind nodes are privileged containers that share the host kernel. On cluster creation, kluster raises `fs.inotify.max_user_instances`/`max_user_watches` inside the node — which, because the kernel is shared, raises them on the **host**, not just the container. This persists until reboot and is not reverted by `kluster down` (other kind clusters on the same machine may depend on the raised limit). A one-line notice is printed when this happens.

**GitHub Actions example:**

```yaml
jobs:
  integration:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Install kluster
        run: curl -fsSL https://raw.githubusercontent.com/bytepunx/kluster/main/install.sh | bash

      - name: Bring up cluster
        run: kluster --provider kind up --profile spire --name ci-spire

      - name: Export kubeconfig
        run: kluster --provider kind kubeconfig --name ci-spire --output ${{ runner.temp }}/ci-spire.yaml

      - name: Run tests
        run: go test ./...
        env:
          KUBECONFIG: ${{ runner.temp }}/ci-spire.yaml

      - name: Tear down cluster
        if: always()
        run: kluster --provider kind down --name ci-spire
```

---

## Profiles

Profiles declare a set of addons and any post-install configuration. They are composable — `signet` builds on top of `spire`, and `authstar` builds on top of `signet`.

> **`spire` vs. `signet`:** the `spire` profile installs the SPIFFE/SPIRE workload
> identity substrate; the `signet` profile installs [Signet](https://github.com/bytepunx/signet)
> itself on top of it. `spire` was previously (and confusingly) named `signet`
> before this distinction existed.

### `spire`

Installs SPIFFE/SPIRE workload identity — a prerequisite for Signet, not Signet itself:

| Component | Purpose |
|---|---|
| **cert-manager** | TLS certificate lifecycle |
| **SPIRE Server + Agent** | SVID issuance and workload attestation, from SPIFFE's maintained `spire-crds` and `spire` charts at `https://spiffe.github.io/helm-charts-hardened/` |
| **SPIRE Controller Manager** | `ClusterSPIFFEID` CRD-driven registration |
| **Traefik** | Ingress with TLS termination via cert-manager |

SPIFFE trust domain defaults to `dev.cluster.local`. Override with `--trust-domain`.

**Dev-only identity scope:** by default every workload in every namespace other than kluster's own infrastructure (`kube-system`, `spire-system`, `cert-manager`, `monitoring`, `argocd`, `dex`) automatically receives an SVID with the ID `spiffe://<trust-domain>/ns/<namespace>/sa/<service-account>` — no per-workload registration needed. No production trust domain issues identities this broadly; this exists purely so a test workload just works without extra setup.

```bash
kluster up --profile spire --name dev-spire --trust-domain myteam.local
```

### `signet`

Composes the `spire` profile and installs Signet itself, pulled directly from Signet's published OCI Helm chart:

| Component | Purpose |
|---|---|
| **Signet** | SPIFFE-native configuration and secrets management |
| **CockroachDB** | In-cluster, single-node (dev-only; disable for a real backend) |

Fully unattended: kluster generates Signet's master key and audit-chain key and pre-seeds the Kubernetes Secret Signet's auto-unseal mode reads, so the deployment comes up already unsealed — no `signet init` step required. Not for production use; it exists purely so a local test cluster is immediately usable.

**Dev-only posture:** CockroachDB runs single-node and insecure (root, no TLS); the audit-chain key is passed via Helm values, so it's readable via `helm get values signet -n signet`. The master key that actually gates access to encrypted secrets is never passed this way — it's pre-seeded directly as a Kubernetes Secret and never travels through Helm.

```bash
kluster up --profile signet --name dev-signet
```

### `authstar`

Composes the `signet` profile, installs AuthStar's dependencies, and deploys AuthStar itself:

| Component | Purpose |
|---|---|
| **RabbitMQ** | Shared message broker (single-node + management UI); AuthStar's per-service RabbitMQ credentials are delivered through Signet |
| **RabbitMQ Messaging Topology Operator** | Declarative vhosts, users, and permissions for AuthStar |
| **Dex** | Local OIDC provider for end-to-end auth flow testing |
| **Postgres** | Database for `tower`, `keep`, and `herald` |
| **ClickHouse** | Database for `chronicle` |
| **AuthStar** | `tower`, `keep`, `herald`, `portcullis`, `web`, `chronicle`, `steward`, `lookout` in the `authstar` namespace, wired to Signet by their own SVIDs |

When it finishes, `kluster up` prints the path of a local file holding the `tower` and `herald` operator bearer tokens: `<user-config-dir>/kluster/<name>-authstar-tokens.yaml` (on Linux, `~/.config/kluster/`).

Postgres runs with the `small` resources preset by default, because the chart's own `nano` preset is too small for AuthStar's services and its integration tests time out against it. Choose another with `--postgres-preset` or the `postgres-preset` key of `kluster.yaml`; see [Postgres sizing](#postgres-sizing).

```bash
kluster up --profile authstar --name dev-authstar
kluster up --profile authstar --postgres-preset medium --name dev-authstar
```

### Postgres sizing

The `postgres` addon sizes its primary with the Bitnami chart's `primary.resourcesPreset`. Set it with `--postgres-preset` or the `postgres-preset` key of `kluster.yaml`; the flag wins over the file.

| Value | Meaning |
|---|---|
| `nano`, `micro`, `small`, `medium`, `large`, `xlarge`, `2xlarge` | The chart's preset of that size, smallest first |
| `none` | No requests or limits |
| *(unset)* | The profile's default: `small` under `authstar`, otherwise the chart's own, `nano` |

Any other value fails `kluster up` before a cluster is created, with the list of valid presets. To get the chart's `nano` under `authstar`, set `--postgres-preset nano`.

### Dex settings

The `dex` addon gives Dex one static OIDC client, `authstar`, and one static user, `admin@example.com` with the password `password`. The `dex:` block of `kluster.yaml` adds to these defaults. It never replaces them.

| Key | What it does |
|---|---|
| `redirect-uris` | Absolute URLs added to the `authstar` client's redirect URIs, after the defaults `http://localhost:8080/auth/callback` and `http://localhost:3000/callback` |
| `static-users` | Users added to Dex's password database, after `admin@example.com` |

Each entry of `static-users` takes these keys:

| Key | Required | What it does |
|---|---|---|
| `email` | yes | The user's email, which they sign in with. It may not be `admin@example.com` or repeat another entry's. |
| `password` | one of `password` and `hash` | A password kluster hashes with bcrypt when it installs Dex |
| `hash` | one of `password` and `hash` | A 60-character bcrypt hash of the password, used as given |
| `username` | no | The user's name in Dex. Defaults to the part of the email before `@`. |
| `user-id` | no | The user's ID in Dex. Defaults to an ID derived from the email, the same on every run. |

No flag sets these. They live in `kluster.yaml`, so every `kluster up` that reads the file applies them again. A cluster's [state marker](#finishing-an-incomplete-cluster) records them, so finishing an incomplete cluster compares them like any other setting. `kluster up` fails before a cluster is created when a URI is not absolute, a user has neither or both of `password` and `hash`, a hash is not a valid bcrypt hash, or the block holds a key it does not know.

### Optional addons

Any profile accepts `--addon` flags for opt-in components. `observability` and `tracing` are addon *groups* (themselves backed by a profile) rather than a single addon — `--addon` resolves either kind by name:

| `--addon` value | Installs | Notes |
|---|---|---|
| `observability` | Prometheus + Grafana | addon group |
| `tracing` | Loki + Tempo | addon group |
| `argocd` | ArgoCD | UI at `argocd.<trust-domain>`; admin password: `kluster-admin` |
| `rabbitmq` | RabbitMQ | Shared broker in the `rabbitmq` namespace; needs no Signet; credential in the Secret `rabbitmq-credentials` |

```bash
kluster up --profile spire --addon observability --addon tracing --name dev-full
kluster up --profile spire --addon argocd --name dev-gitops
kluster up --profile spire --addon rabbitmq --name dev-broker
```

**Connecting to RabbitMQ:** the `rabbitmq` addon writes its credential to the Secret `rabbitmq-credentials` in the `rabbitmq` namespace, for your own workloads and projects to read. Its keys are `username`, `password`, `host`, `amqp-uri` (on the default vhost), and `management-uri`:

```bash
kubectl -n rabbitmq get secret rabbitmq-credentials -o jsonpath='{.data.amqp-uri}' | base64 -d
```

**Reaching `argocd.<trust-domain>` from your host:** kluster doesn't map any host port to Traefik or touch `/etc/hosts`, so that hostname isn't resolvable or reachable out of the box. Port-forward Traefik directly and add a hosts entry pointing at loopback:

```bash
kubectl port-forward -n kube-system svc/traefik 8443:443 &
echo "127.0.0.1 argocd.dev.cluster.local" | sudo tee -a /etc/hosts
```

Then browse to `https://argocd.dev.cluster.local:8443`. This is a rough edge in the current tooling (no k3d port mapping, no hosts-file automation), called out here so the documented login flow is actually followable.

---

## Default credentials (dev only)

These addons install with a fixed, well-known credential. This is fine for a disposable local cluster: every service is `ClusterIP`, and the k3d API server listens on `127.0.0.1` only, so the only way in is through your own kubeconfig. Don't reuse these anywhere that matters:

| Service | Credential | Notes |
|---|---|---|
| RabbitMQ | Random per cluster | Generated on every `kluster up` and stored in the Secret `rabbitmq/rabbitmq-credentials`; see [Connecting to RabbitMQ](#optional-addons) |
| Grafana | `admin` / `admin` | |
| Dex | `admin@example.com` / `password` | Static user for OIDC flow testing; add your own with [Dex settings](#dex-settings) |
| Dex OAuth client | `authstar` / `authstar-dev-secret` | Fixed — AuthStar's config depends on this exact value |
| ArgoCD | `admin` / `kluster-admin` | UI at `argocd.<trust-domain>` |

---

## Command reference

### `kluster setup`

Checks for required tools and installs anything missing. Run this once after installing kluster.

```text
kluster setup [--dry-run]
```

```text
  ✓ docker 29.2.1
  ✓ kubectl v1.33.0
```

Docker is never auto-installed — clear instructions are printed based on your OS and distro. kubectl is installed via Homebrew on macOS or `curl` on Linux.

| Flag | Description |
|---|---|
| `--dry-run` | Print what would be installed without making changes |

---

### `kluster up`

Creates a new cluster and installs the requested profile.

```text
kluster up [flags]
```

| Flag | Default | Description |
|---|---|---|
| `--name` | *(from `kluster.yaml` or required)* | Cluster name |
| `--profile` | `spire` | Profile to install: `spire`, `signet`, `authstar` |
| `--addon` | | Additional opt-in addons: `observability`, `tracing`, `argocd`. Repeatable. |
| `--trust-domain` | `dev.cluster.local` | SPIFFE trust domain |
| `--k3s-version` | latest stable | k3s version tag (k3d only; ignored by kind) |
| `--postgres-preset` | the profile's: `small` under `authstar`, else `nano` | Postgres resources preset; see [Postgres sizing](#postgres-sizing) |

Progress is displayed with per-step timing. On a warm machine with cached images, `spire` takes roughly 3 minutes.

#### Finishing an incomplete cluster

When `kluster up` fails or is stopped after it creates the cluster, the cluster stays, incomplete. [`kluster status`](#kluster-status) says so and names what is missing. Run the same `kluster up` again to finish it: it installs the missing addons, waits for each, and runs the profile's configuration. It leaves alone what is already installed and ready.

```bash
kluster up --profile authstar --name dev-authstar   # fails or is interrupted
kluster up --profile authstar --name dev-authstar   # finishes it
```

`kluster up` refuses, and changes nothing, when the existing cluster:

| Cluster | What to do |
|---|---|
| Is complete | Use it, or `kluster down` first to replace it |
| Is incomplete, but was started with another profile, addons, trust domain, or Postgres preset | Run the command the error prints, or `kluster down` |
| Is still being brought up by another `kluster up` | Wait for that one to end |
| Is not running | Start it, or `kluster down` |
| Has no record of its progress: an older kluster, or something else, made it, or it was stopped while the cluster itself was being created | `kluster down`, then `kluster up` |

---

### `kluster down`

Destroys a named cluster and removes its kubeconfig entry.

```text
kluster down [--name <name>] [--yes]
```

If the cluster name was resolved from a `./kluster.yaml` in the current directory (rather than an explicit `--name`), `down` prompts for confirmation and shows where the name came from — cloning a repo containing a `kluster.yaml` shouldn't be able to silently steer a `down` at whatever cluster name it declares. Pass `--yes` to skip the prompt (CI/scripts); an explicit `--name` always skips it too.

| Flag | Default | Description |
|---|---|---|
| `--name` | *(from `kluster.yaml` or required)* | Cluster name |
| `--yes`, `-y` | `false` | Skip the confirmation prompt |

---

### `kluster status`

Lists all clusters managed by the active provider, and whether each holds everything its `kluster up` was to install.

```text
kluster status
```

Output:

```text
NAME          RUNNING  AGE      STATE       MISSING
dev-spire     yes      14m3s    complete    -
dev-authstar  yes      2h1m40s  incomplete  addons: clickhouse; configure: spire, signet, authstar
old-spire     yes      97h5m2s  unknown     -
```

| State | Meaning |
|---|---|
| `complete` | Every addon was installed and became ready, and every profile's configuration ran |
| `incomplete` | `kluster up` failed or was stopped, or is still running. `MISSING` names the addons not installed and ready, and the profiles whose configuration has not run. See [Finishing an incomplete cluster](#finishing-an-incomplete-cluster). |
| `unknown` | The cluster is not running, cannot be reached, or has no record of its progress, as one made by an older kluster has not |

The state says how far `kluster up` got. It does not watch the addons of a complete cluster.

---

### `kluster use`

Merges the cluster's kubeconfig into `~/.kube/config` and switches the active context. This is the fastest way to point `kubectl` and other tooling at a kluster cluster.

```text
kluster use <name>
```

```bash
kluster use dev-spire
# Switched to context "k3d-dev-spire".
```

To switch back to a different context afterwards:

```bash
kubectl config use-context <other-context>
```

---

### `kluster kubeconfig`

Outputs or merges the kubeconfig for a named cluster.

```text
kluster kubeconfig --name <name> [flags]
```

| Flag | Default | Description |
|---|---|---|
| `--name` | *(from `kluster.yaml` or required)* | Cluster name |
| `--output` | stdout | Write kubeconfig to a file |
| `--merge` | false | Merge into `~/.kube/config` and switch context (same as `kluster use`) |

```bash
# Print to stdout
kluster kubeconfig --name dev-spire

# Write to file (useful in CI)
kluster kubeconfig --name ci-spire --output /tmp/ci-spire.yaml
```

---

### `kluster charts list`

Shows the currently pinned Helm chart versions.

```text
kluster charts list
```

Output:

```text
ADDON          VERSION
cert-manager   v1.16.3
spire-crds     0.6.1
spire          0.31.1
traefik        35.2.0
argocd         7.8.0
rabbitmq       16.3.4
dex            0.20.0
prometheus     27.5.0
grafana        8.10.3
loki           6.26.0
tempo          1.16.0

Updated 2026-06-24 21:30 UTC
```

If no versions file exists yet, kluster prints guidance and fetches automatically on the next `kluster up`.

---

### `kluster charts update`

Fetches the latest stable version of every chart from its upstream repository and saves the result. Changed versions are shown with `→` arrows.

```text
kluster charts update
```

Output:

```text
Checking for updated chart versions...
  cert-manager   v1.16.2  →  v1.16.3
  spire          0.31.1
  traefik        35.2.0
  ...

1 chart(s) updated.
Saved to ~/.config/kluster/chart-versions.yaml
```

---

## Chart version pinning

On first run, kluster fetches the latest stable version of each chart and caches it at:

```text
~/.config/kluster/chart-versions.yaml
```

All subsequent `kluster up` invocations on that machine use the cached versions, ensuring reproducible installs over time — the file is per-machine, generated whenever it's first missing, so two teammates who each first ran `kluster up` a week apart will have different pins out of the box. To actually share pins across a team, commit `~/.config/kluster/chart-versions.yaml` somewhere your team pulls from (a dotfiles repo, or your project repo with `--config`-style tooling) and have everyone use that copy.

Note also that any addon not in `versions.Catalog` (currently just `signet`, since its chart is OCI-only — see the [`signet` profile](#signet) above) is never pinned by this file at all; it always resolves to the latest published chart.

Run `kluster charts update` when you want to pull in newer chart versions.

**Upgrading from kluster 1.3.x or earlier:** run `kluster up` as usual; there is nothing to change by hand. SPIRE now comes from SPIFFE's maintained repository, `https://spiffe.github.io/helm-charts-hardened/`, as two charts, `spire-crds` then `spire`. A versions file from before that move pins `spire: 0.13.0` and has no `spire-crds`. Before it creates the cluster, `kluster up` raises a `spire` pin older than 0.31.1 to 0.31.1 and an absent or older `spire-crds` pin to 0.6.1, saves the file, and says so:

```text
warning: /home/you/.config/kluster/chart-versions.yaml pinned SPIRE charts this kluster does not support — now pins spire-crds 0.6.1 (was unpinned), spire 0.31.1 (was 0.13.0)
```

Every other pin stays as it was. If your team shares the file, commit the updated copy. To refresh all the charts as well, run `kluster charts update`.

---

## Global flags

These flags apply to every command:

| Flag | Default | Description |
|---|---|---|
| `--provider` | `k3d` | Cluster runtime: `k3d` (local) or `kind` (CI) |
| `--config` | `./kluster.yaml` | Config file path |

The `--provider` flag must be consistent across all commands for the same cluster. A cluster created with `--provider kind` must be managed with `--provider kind`.
