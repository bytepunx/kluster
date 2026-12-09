---
title: "Docker"
updated: 2026-12-09
status: active
topics: [kluster-lib]
---

# Docker

| What | Version | Used in |
|------|---------|---------|
| Docker Engine on the host | Any current | Both providers; the only runtime prerequisite |
| `github.com/docker/docker` | v28.5.2+incompatible | `kluster-lib/provider/` (kind cluster age) and transitively through k3d and kind |
| `github.com/docker/go-connections` | v0.8.1 | `kluster-lib/provider/` |

**Known issue:** govulncheck reports GO-2026-5746 in `github.com/docker/docker` with no fixed version upstream; see [I-0001](../issues/I-0001-govulncheck-reports-go-2026-5746-in-docker-docker-with-no-fix-upstream.md).

**Pinned by `replace`:** k3d v5.9.0 does not build against `github.com/docker/cli` v29, nor `github.com/docker/docker` v28.5.2 against `github.com/moby/go-archive` v0.2, so `kluster-lib/go.mod` replaces them with v28.5.2+incompatible and v0.1.0. A `replace` applies only in the main module, so `kluster/go.mod` repeats both, and any other module importing `kluster-lib` must too.
