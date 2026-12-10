---
title: System overview
updated: 2026-12-10
status: active
topics: [all]
---

# System overview

kluster creates disposable, single-node Kubernetes clusters on a developer machine or CI runner, with a named **profile** installed and wired together: SPIFFE/SPIRE workload identity, Signet, or the full AuthStar stack. It is the local test environment for [Signet](https://github.com/bytepunx/signet) and [AuthStar](https://github.com/bytepunx/authstar).

## Parts

| Part | Path | Role |
|------|------|------|
| `kluster` CLI | `kluster/` | Cobra commands. Reads flags and `kluster.yaml`, builds a `ClusterConfig`, calls `kluster-lib`, renders progress. No automation logic ([ADR-0002](../adrs/0002-kluster-lib-holds-all-automation-the-cli-is-a-thin-shell.md)). |
| `cluster` | `kluster-lib/cluster/` | Orchestration: resolves profiles and addons, orders them, creates the cluster, installs, configures. |
| `provider` | `kluster-lib/provider/` | The `Provider` interface and its k3d and kind implementations. See [providers.md](providers.md). |
| `addon` | `kluster-lib/addon/` | One installable unit per file, plus the server-side-apply helper, the SVID probe, and the Signet admin client. |
| `profile` | `kluster-lib/profile/` | Named compositions of addons with post-install `Configure` steps. See [profiles-and-addons.md](profiles-and-addons.md). |
| `versions` | `kluster-lib/versions/` | Chart-version pinning in `~/.config/kluster/chart-versions.yaml`. |
| `rabbitmq-provisioner` | `images/rabbitmq-provisioner/` | Node image run in-cluster by the `authstar` profile to provision per-service RabbitMQ credentials through Signet. |
| `rabbitmq-kickr` | `images/rabbitmq-kickr/` | RabbitMQ image with kickr, which injects RabbitMQ's bootstrap credential from Signet. Still built, but no profile runs it since the `rabbitmq` addon became a plain broker ([ADR-0009](../adrs/0009-rabbitmq-is-a-shared-broker-independent-of-signet.md)). |

## Layers

```mermaid
flowchart TB
    P["Profiles<br/>spire · signet · authstar · observability · tracing"]
    A["Addons<br/>cert-manager · spire · traefik-tls · signet · rabbitmq · rabbitmq-topology-operator<br/>dex · postgres · clickhouse · argocd · prometheus · grafana · loki · tempo"]
    C["Core, bundled by k3s or kind<br/>CNI · CoreDNS · metrics-server · local-path-provisioner"]
    R["Runtime<br/>k3d (default) · kind (CI)"]
    P -- composes --> A
    A -- installs into --> C
    C -- runs on --> R
```

## How `kluster up` runs

```mermaid
sequenceDiagram
    participant CLI as kluster CLI
    participant C as cluster.Up
    participant V as versions
    participant Pr as Provider
    participant A as Addons
    participant Pf as Profiles
    CLI->>C: ClusterConfig (name, profiles, addons, trust domain)
    C->>C: resolve profiles, collect addons, topological sort
    Note over C: unknown names or cycles fail here, before anything is created
    C->>V: Ensure chart-versions.yaml
    alt no such cluster
        C->>Pr: Create cluster
        C->>C: write the state marker
    else incomplete, same settings
        C->>C: read the state marker, clear pending Helm releases
    else any other
        C-->>CLI: refuse
    end
    loop each addon in order, not yet installed and Ready
        C->>A: Install, then Ready
        C->>C: update the marker after each
    end
    loop each profile in dependency order, not yet configured
        C->>Pf: Configure
        C->>C: update the marker
    end
```

The state marker is the ConfigMap `kluster-state` in `kube-system`, which records how far `Up` got ([ADR-0012](../adrs/0012-kluster-keeps-a-cluster-s-progress-in-the-cluster-in-a-configmap-in-kube-system.md)). `kluster status` reads it to report each cluster as complete, incomplete, or unknown. A failure after it is first written returns an error that names both ways on: the same `kluster up` again, which finishes the cluster, or `kluster down`. A resume needs the profiles, addons, trust domain, and Postgres preset recorded in the marker. A per-user lock on the cluster's name, in kluster's cache folder, keeps a second `up` from resuming one still at work. Ordering rules: [ADR-0004](../adrs/0004-profiles-compose-addons-installed-in-topological-order.md).

## Principles

- No shelling out for core operations: k3d, kind, Helm, and Kubernetes are Go libraries called in-process ([ADR-0003](../adrs/0003-use-go-sdks-in-process-never-shell-out-for-core-operations.md)).
- Real identity: SVID issuance is proven by a probe pod, never mocked ([ADR-0005](../adrs/0005-spire-registration-through-clusterspiffeid-with-real-svid-issuance.md)).
- Disposable: every cluster is a fresh install. Credentials and keys are regenerated per cluster, and addons leave namespaces and secrets behind on uninstall because the whole cluster is thrown away.
- Dev-only conveniences are documented, not hidden: see [security.md](security.md).
- Narrow scope: single-node and local-only ([ADR-0007](../adrs/0007-single-node-local-only-with-a-deliberately-narrow-scope.md)).
