---
id: T-0036
type: task
nature: feature
title: Show completeness in kluster status and the resume in kluster up
status: done
parent: S-0009
owner: alex
created: 2026-12-10T20:24:27Z
updated: 2026-12-10T20:52:54Z
transitions:
  - to: ready
    at: 2026-12-10T20:52:04Z
    by: agent-S-0009
  - to: in-progress
    at: 2026-12-10T20:52:04Z
    by: agent-S-0009
  - to: done
    at: 2026-12-10T20:52:54Z
    by: agent-S-0009
stream: S-0009
tags: [kluster]
touches: [kluster/cmd/status.go, kluster/cmd/up.go, kluster/cmd/status_test.go]
after: [T-0035]
usage:
  source: log
  seconds: 50
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2
      output: 1094
      cache_read: 231817
      cache_write: 5760
      cost: 0.1104
---
# T-0036 Show completeness in kluster status and the resume in kluster up

## Work

Waits for T-0035, whose `Status` result it prints.

- `kluster/cmd/status.go`: build the cluster with `cluster.NewDefault`, since `Status` now needs the addons. Keep `NAME`, `RUNNING`, and `AGE` as the first columns, because `scripts/cluster.sh` and flai read the output, and add the new ones after them: `complete`, `incomplete`, or `unknown`, and for an incomplete cluster the missing addons and whether `Configure` ran.
- `kluster/cmd/up.go`: the short help says `up` also finishes an incomplete cluster.

No automation logic goes in the CLI (ADR-0002): it renders what `kluster-lib` returns.

## Done when

- `kluster status` prints the new columns for each of the three states, and an incomplete cluster's line names what is missing.
- `go build ./kluster` and `go test ./kluster/...` pass.

## Notes
