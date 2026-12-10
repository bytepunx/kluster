---
id: T-0041
type: task
nature: remediation
title: Close I-0004 naming the all_only cluster tier that fixed it
status: done
parent: S-0010
owner: alex
created: 2026-12-10T21:39:19Z
updated: 2026-12-10T23:05:11Z
transitions:
  - to: ready
    at: 2026-12-10T23:05:11Z
    by: agent-S-0010
  - to: in-progress
    at: 2026-12-10T23:05:11Z
    by: agent-S-0010
  - to: done
    at: 2026-12-10T23:05:11Z
    by: agent-S-0010
stream: S-0010
tags: [issues]
touches: [design/issues/I-0004-flai-test-on-a-go-path-starts-the-cluster-tier-s-real-k3d-cluster.md, design/issues/summary.md]
after: [T-0039]
usage:
  source: log
  seconds: 0
  models: []
---
# T-0041 Close I-0004 naming the all_only cluster tier that fixed it

## Work

Run `flai issue close I-0004 --reason "<reason>"`. The reason says that the `cluster` tier in `system-flow.yaml` is now `all_only`, so `flai test` on a Go path leaves it out, while `flai verify` still runs it on entering review and at acceptance.

This task waits for T-0039, because the issue closes only once the fix is proven.

## Done when

- `flai issue show I-0004` reports it closed, with that reason.
- `flai check --strict` passes.

## Notes
