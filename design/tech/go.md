---
title: "Go"
updated: 2026-12-09
status: active
topics: [go]
---

# Go

| Version | Used in |
|---------|---------|
| 1.26.3 | `kluster-lib`, `kluster`, and the `go.work` workspace that joins them |

**Why:** k3d, kind, Helm, and client-go are all Go libraries, so cluster lifecycle and chart installs are function calls, not subprocesses ([ADR-0003](../adrs/0003-use-go-sdks-in-process-never-shell-out-for-core-operations.md)).

**Considered:** TypeScript, which has no k3d, kind, or Helm library.
