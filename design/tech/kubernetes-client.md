---
title: "Kubernetes client libraries"
updated: 2026-12-09
status: active
topics: [go]
---

# Kubernetes client libraries

| Module | Version | Used in |
|--------|---------|---------|
| `k8s.io/client-go` | v0.36.3 in `kluster-lib`, v0.37.0 in `kluster` | Both; the workspace builds both at v0.37.0 |
| `k8s.io/api`, `k8s.io/apimachinery` | v0.36.3 | `kluster-lib` |
| `sigs.k8s.io/yaml` | v1.6.0 | `kluster-lib` |

**Why:** typed and dynamic clients, server-side apply of static manifests, readiness waits, TokenRequest, and port-forwarding to Signet's admin port. `sigs.k8s.io/controller-runtime` is present only as an indirect dependency.

The two modules require different client-go versions; `go.work` resolves both to v0.37.0, but `kluster-lib` built on its own uses v0.36.3.
