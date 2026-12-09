---
title: "Helm charts and manifests installed"
updated: 2026-12-09
status: active
topics: [kluster-lib]
---

# Helm charts and manifests installed

kluster installs these into clusters; their versions are resolved per machine into `~/.config/kluster/chart-versions.yaml`, not pinned in the repository. See [profiles-and-addons.md](../system/profiles-and-addons.md#chart-version-pinning).

| Addon | Source |
|-------|--------|
| `cert-manager` | `https://charts.jetstack.io`, chart `cert-manager` |
| `spire` | `https://spiffe.github.io/helm-charts-hardened`, charts `spire-crds` then `spire` ([ADR-0008](../adrs/0008-spire-is-installed-from-spiffe-s-hardened-charts-spire-crds-then-spire-pinned.md)); `spire` 0.31.1 ships SPIRE 1.16.0 |
| `signet` | `oci://ghcr.io/bytepunx/charts/signet`, unpinned |
| `rabbitmq`, `postgres`, `clickhouse` | `https://charts.bitnami.com/bitnami` |
| `rabbitmq-topology-operator` | GitHub releases of `rabbitmq/messaging-topology-operator`, plus the `RabbitmqCluster` CRD from `rabbitmq/cluster-operator` |
| `dex` | `https://charts.dexidp.io`, chart `dex` |
| `argocd` | `https://argoproj.github.io/argo-helm`, chart `argo-cd` |
| `prometheus` | `https://prometheus-community.github.io/helm-charts` |
| `grafana`, `loki`, `tempo` | `https://grafana.github.io/helm-charts` |

The `rabbitmq` addon runs `docker.io/bitnamilegacy/rabbitmq:4.1.3-debian-12-r1`, pinned in `kluster-lib/addon/rabbitmq.go`: Bitnami's free `bitnami` organisation no longer serves that tag ([ADR-0009](../adrs/0009-rabbitmq-is-a-shared-broker-independent-of-signet.md)).

Images kluster builds: `bytepunx/rabbitmq-provisioner` (`images/rabbitmq-provisioner/`), which the `authstar` profile runs, and `bytepunx/rabbitmq-kickr` (`images/rabbitmq-kickr/`, Bitnami legacy RabbitMQ with kickr), which no profile runs since ADR-0009. AuthStar's images are `bytepunx/authstar-<service>:latest`.
