---
id: T-0039
type: task
nature: improvement
title: Mark the cluster tier all_only, so flai test on a Go path leaves it out
status: backlog
parent: S-0010
owner: alex
created: 2026-12-10T21:39:15Z
updated: 2026-12-10T21:39:15Z
transitions: []
stream: S-0010
tags: [tooling, testing]
touches: [system-flow.yaml, docs/contributors/index.md]
---
# T-0039 Mark the cluster tier all_only, so flai test on a Go path leaves it out

## Work

In `system-flow.yaml`, add `all_only: true` to the `cluster` tier of `tests`. Keep its `paths`: they still say which stories need the tier. Change the comment on the tier to say that `flai test` on paths leaves it out, and that `flai test cluster` runs it by name. Edit the file directly. `flai manifest set tests` drops the block's comments (I-0005).

Do not use `manual`. `flai verify` never selects a manual tier, so review and acceptance would lose the cluster test.

In `docs/contributors/index.md`, section "Test tiers in the story workflow", say that `flai test` on paths never runs `cluster`, and that `flai test cluster` or `make cluster` runs it. Bump `updated`. `design/workflows/board.md` stays as it is.

This task waits for nothing.

## Done when

- `flai test kluster-lib/cluster/cluster.go`, run in the worktree, passes without listing the `cluster` tier or starting a k3d cluster. This is the test that reproduces I-0004: before the change, the same command went on to `cluster`.
- `flai check --strict` passes with the edited tier.
- `git diff main -- system-flow.yaml` shows only the `cluster` tier changed, with its `paths` the same and every other comment kept.
- The contributors guide says how to run the tier by name, and the `markdown` tier passes.

## Notes
