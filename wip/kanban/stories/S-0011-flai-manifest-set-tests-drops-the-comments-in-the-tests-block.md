---
id: S-0011
type: story
nature: remediation
title: flai manifest set tests drops the comments in the tests block
status: backlog
owner: alex
created: 2026-12-10T21:38:08Z
updated: 2026-12-10T21:48:20Z
transitions: []
tags: []
topics: [tooling]
touches: [design/conventions/tooling.md, design/issues/I-0005-flai-manifest-set-tests-drops-the-comments-in-the-tests-block.md, design/issues/summary.md]
agent:
  harness: claude-code
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 9
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 8
          output: 54
          cache_read: 166424
          cache_write: 71470
          cost: 0.2547
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1m
    by: flai
    at: 2026-12-10T21:38:08Z
forecast:
  duration: 5m
  delivery: 2026-12-10T22:00:00Z
  basis: "flai forecast: median 49 s per unit of size over 8 done stories, times size 5 (2 criteria, 3 touches); behind S-0009 and S-0010 in the pull order."
  by: planner-S-0011
  at: 2026-12-10T21:39:45Z
finalized:
  by: alex
  at: 2026-12-10T21:48:20Z
---
# S-0011 flai manifest set tests drops the comments in the tests block

## Goal

This story remediates [I-0005](../../../design/issues/I-0005-flai-manifest-set-tests-drops-the-comments-in-the-tests-block.md), "flai manifest set tests drops the comments in the tests block". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0005 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0005 is closed with `flai issue close I-0005 --reason` saying what fixed it

## Tasks
- T-0040 Add a project rule to edit the manifest's tests block by hand, not with flai manifest set tests
- T-0042 Close I-0005 with its cause, the local rule, and the flai fix it waits on

## Notes

Cost of delay inputs set by flai from I-0005. time_lost_per_cycle 1m: 1m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-10T20:52:21Z, 0 days before this story; under one cycle counts as one).

### Planning

Cause, read in flai's source at 1.115.56 and not run: `testsLines` (`flai/internal/manifest/settings.go` in system-flow) writes the `tests` list from its parsed tiers, which hold no comments. Only the comment on the `tests:` line survives. The code is flai's, so no change in this repository fixes it.

Proposed fix, pending the operator's answer on TH-0019: a project rule in `design/conventions/tooling.md` to edit the `tests` block by hand, then close I-0005 naming the flai fix it waits on. No test fits, since there is no kluster code to test.

Touches. The story declared none.

| Path | Source | Why |
|------|--------|-----|
| `design/conventions/tooling.md` | layout | the rule goes under its `## Project additions` |
| `design/issues/I-0005-flai-manifest-set-tests-drops-the-comments-in-the-tests-block.md` | declared by criterion 2 | `flai issue close` writes it |
| `design/issues/summary.md` | co-change | `flai touches suggest` lists it; `flai issue close` regenerates it |

No folder touch, and no `after`: this story reads no output of another open story.

Forecast: 5m, from `flai forecast` with these touches, kept. S-0005, a like story of one rule and an issue close, took 2 minutes from start to review.

Cost of delay: no value. `flai cod S-0011` needs `planning.hour_rate`, asked on TH-0019. The input, 1m, is flai's and left as it was.
