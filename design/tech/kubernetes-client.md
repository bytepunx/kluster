---
title: "Kubernetes client libraries"
updated: 2026-12-09
status: active
topics: [go]
---

# Kubernetes client libraries

| Module | Version | Used in |
|--------|---------|---------|
| `k8s.io/client-go` | v0.37.4 | `kluster-lib` and `kluster` |
| `k8s.io/api`, `k8s.io/apimachinery` | v0.37.4 | `kluster-lib` |
| `sigs.k8s.io/yaml` | v1.6.0 | `kluster-lib` |

**Why:** typed and dynamic clients, server-side apply of static manifests, readiness waits, TokenRequest, and port-forwarding to Signet's admin port. `sigs.k8s.io/controller-runtime` is present only as an indirect dependency.

Both modules require the same version, so `kluster-lib` builds on its own (`GOWORK=off`) with the client-go the workspace builds. Raise all three together, in both modules. Helm v4, k3d, kind, and controller-runtime resolve with v0.37.4 without forcing another version.
