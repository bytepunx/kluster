---
id: T-0010
type: task
nature: improvement
title: Test that every addon requires each addon its install calls
status: done
parent: S-0001
owner: alex
created: 2026-12-09T16:58:35Z
updated: 2026-12-09T18:16:34Z
transitions:
  - to: ready
    at: 2026-12-09T18:08:28Z
    by: agent-S-0001
  - to: in-progress
    at: 2026-12-09T18:08:28Z
    by: agent-S-0001
  - to: done
    at: 2026-12-09T18:16:34Z
    by: agent-S-0001
stream: S-0001
tags: [kluster-lib, test]
touches: [kluster-lib/addon/requires_test.go]
after: [T-0008]
usage:
  source: log
  seconds: 486
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 22
      output: 6400
      cache_read: 1873110
      cache_write: 29704
      cost: 0.7182
---
# T-0010 Test that every addon requires each addon its install calls

## Work

Waits for T-0008: until `rabbitmq.go` stops calling Signet, this test fails on it.

Add `kluster-lib/addon/requires_test.go`. For each registered addon, find the Signet calls its source makes (`SeedSignetSecret`, `SeedSignetAdminTokenSecret`, the Signet admin client, or Signet's Service address), for example by parsing the package's files with `go/parser` and walking each addon's methods, and fail when such an addon's `Requires()` does not contain `signet`. Name the addon and the call in the failure. Extend the same check to the other cross-addon calls the code makes today, such as the Topology Operator reading the `rabbitmq` namespace, where it is cheap to.

Prove the test bites: temporarily add a Signet call to an addon without `signet` in its `Requires()`, see it fail, and remove the change.

## Done when

- `go test ./kluster-lib/addon/...` passes, and fails with the addon's name when an addon calls Signet without requiring `signet`.
- What you checked to prove it bites is in this task's Notes.

## Notes
