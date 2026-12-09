---
title: "k3d"
updated: 2026-12-09
status: active
topics: [kluster-lib]
---

# k3d

| Module | Version | Used in |
|--------|---------|---------|
| `github.com/k3d-io/k3d/v5` | v5.9.0 | `kluster-lib/provider/k3d.go` |

**Why:** the default runtime. k3s in Docker, no VM, several named clusters side by side, imported as a Go library ([ADR-0001](../adrs/0001-k3d-is-the-primary-cluster-runtime-kind-the-ci-alternative.md)). The k3s version defaults to the one k3d v5.9.0 was built with. Details: [providers.md](../system/providers.md).

**Considered:** bare k3s (needs a VM off Linux), kind alone.
