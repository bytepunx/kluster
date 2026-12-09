---
id: T-0005
type: task
nature: feature
title: Require client-go, api, and apimachinery v0.37.4 in both Go modules
status: done
parent: S-0002
owner: alex
created: 2026-12-09T16:57:28Z
updated: 2026-12-09T17:05:26Z
transitions:
  - to: ready
    at: 2026-12-09T16:57:39Z
    by: agent-S-0002
  - to: in-progress
    at: 2026-12-09T16:57:39Z
    by: agent-S-0002
  - to: done
    at: 2026-12-09T17:05:26Z
    by: agent-S-0002
stream: S-0002
tags: []
touches: [kluster-lib/go.mod, kluster-lib/go.sum, kluster/go.mod, kluster/go.sum, go.work.sum]
usage:
  source: log
  seconds: 467
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 18
      output: 2651
      cache_read: 994466
      cache_write: 24856
      cost: 0.4508
---

# T-0005 Require client-go, api, and apimachinery v0.37.4 in both Go modules

## Work

Raise `k8s.io/client-go`, `k8s.io/api`, and `k8s.io/apimachinery` to v0.37.4, the latest stable release, in `kluster-lib/go.mod` and `kluster/go.mod`, tidy both modules with `GOWORK=off`, and sync the workspace. First layer: waits for nothing.

## Done when

- Both modules require v0.37.4 of all three.
- `kluster-lib` builds and tests with `GOWORK=off` and inside the workspace.
- Helm v4, k3d, kind, and controller-runtime still resolve; any forced version is noted on S-0002.

## Notes
