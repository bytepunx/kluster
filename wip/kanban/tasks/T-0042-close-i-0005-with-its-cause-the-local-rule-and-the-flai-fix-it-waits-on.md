---
id: T-0042
type: task
nature: remediation
title: Close I-0005 with its cause, the local rule, and the flai fix it waits on
status: done
parent: S-0011
owner: alex
created: 2026-12-10T21:39:24Z
updated: 2026-12-10T23:05:12Z
transitions:
  - to: ready
    at: 2026-12-10T23:03:49Z
    by: agent-S-0011
  - to: in-progress
    at: 2026-12-10T23:03:49Z
    by: agent-S-0011
  - to: done
    at: 2026-12-10T23:05:12Z
    by: agent-S-0011
stream: S-0011
tags: [tooling]
touches: [design/issues/I-0005-flai-manifest-set-tests-drops-the-comments-in-the-tests-block.md, design/issues/summary.md]
after: [T-0040]
usage:
  source: log
  seconds: 83
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2
      output: 424
      cache_read: 108686
      cache_write: 6775
      cost: 0.0844
---
# T-0042 Close I-0005 with its cause, the local rule, and the flai fix it waits on

## Work

Run `flai issue close I-0005 --reason` in the story's worktree. The reason says:

- the cause: flai's `testsLines` (`flai/internal/manifest/settings.go` in system-flow) writes the `tests` list from its parsed tiers, which hold no comments, so `flai manifest set tests` keeps only the comment on the key's own line
- what stops it here: T-0040's rule in `design/conventions/tooling.md`, or the flai version that keeps the comments
- where flai's own fix stands, as the operator's answer on the plan thread says. Do not claim flai is fixed unless T-0040 saw it keep the comments.
- why there is no test: the defect is in flai's code, not kluster's.

Then tick the criteria with `flai criteria tick`, once each holds.

It waits for T-0040, whose result the reason cites.

## Done when

- `design/issues/I-0005-flai-manifest-set-tests-drops-the-comments-in-the-tests-block.md` is closed with that reason, and `design/issues/summary.md` no longer lists it.
- `flai check --strict` passes.

## Notes
