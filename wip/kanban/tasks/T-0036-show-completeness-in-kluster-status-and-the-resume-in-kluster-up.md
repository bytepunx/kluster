---
id: T-0036
type: task
nature: feature
title: Show completeness in kluster status and the resume in kluster up
status: backlog
parent: S-0009
owner: alex
created: 2026-12-10T20:24:27Z
updated: 2026-12-10T20:24:27Z
transitions: []
stream: S-0009
tags: [kluster]
touches: [kluster/cmd/status.go, kluster/cmd/up.go]
after: [T-0035]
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
