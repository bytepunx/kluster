---
title: Technology index
updated: 2026-12-10
status: active
---

# Technology choices

One file per technology: version, where used, why chosen, what was considered.

| Technology | Version | Used in | File |
|------------|---------|---------|------|
| Go | 1.26.3 | `kluster-lib`, `kluster` | [go.md](go.md) |
| k3d | v5.9.0 | `kluster-lib/provider` | [k3d.md](k3d.md) |
| kind | v0.32.0 | `kluster-lib/provider` | [kind.md](kind.md) |
| Docker | v28.5.2 client | `kluster-lib/provider`, host | [docker.md](docker.md) |
| Helm SDK, go-helm-client | v4.2.4, v0.13.2 | `kluster-lib/addon` | [helm.md](helm.md) |
| client-go, api, apimachinery | v0.36.3 / v0.37.0 | both modules | [kubernetes-client.md](kubernetes-client.md) |
| Signet client, SOPS, gRPC | v0.10.4, v3.13.3, v1.83.2 | `kluster-lib/addon` | [signet.md](signet.md) |
| Cobra, Viper | v1.10.2, v1.21.0 | `kluster` | [cli.md](cli.md) |
| semver, logrus, x/crypto, yaml.v3 | see file | `kluster-lib` | [support-libraries.md](support-libraries.md) |
| Node.js | 22 | `images/rabbitmq-provisioner` | [node.md](node.md) |
| golangci-lint | v2 (CI: v2.12.2) | `make lint`, the `lint` test tier, CI | [golangci-lint.md](golangci-lint.md) |
| Installed charts and images | per machine | clusters | [helm-charts.md](helm-charts.md) |
