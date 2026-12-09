---
title: "Helm SDK and go-helm-client"
updated: 2026-12-09
status: active
topics: [kluster-lib]
---

# Helm SDK and go-helm-client

| Module | Version | Used in |
|--------|---------|---------|
| `helm.sh/helm/v4` | v4.2.4 | `kluster-lib/addon/` |
| `github.com/mittwald/go-helm-client` | v0.13.2 | `kluster-lib/addon/`, through `ClusterHandle.HelmClientFor` |

**Why:** installs every Helm-chart addon in-process, with no `helm` binary ([ADR-0003](../adrs/0003-use-go-sdks-in-process-never-shell-out-for-core-operations.md)). go-helm-client wraps the SDK's action configuration; one client is built per namespace because Helm keeps release state in it.
