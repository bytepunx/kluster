---
title: "Signet client and SOPS"
updated: 2026-12-09
status: active
topics: [kluster-lib]
---

# Signet client and SOPS

| Module | Version | Used in |
|--------|---------|---------|
| `github.com/bytepunx/signet` | v0.10.4 | `kluster-lib/addon/signet_admin.go`: Signet's admin gRPC API |
| `github.com/getsops/sops/v3` | v3.13.3 | `kluster-lib/addon/signet_admin.go`: encrypts bundles before `SyncBundle` |
| `google.golang.org/grpc` | v1.83.2 | `kluster-lib/addon/signet_admin.go` |

**Why:** kluster pushes secrets and config into Signet the way `signet bundle push` does, so the `rabbitmq` addon and the `authstar` profile come up with no manual step. Signet itself is installed from its OCI chart, which is not version-pinned ([ADR-0006](../adrs/0006-the-spire-profile-is-identity-only-the-signet-profile-installs-signet-from-its.md)).
