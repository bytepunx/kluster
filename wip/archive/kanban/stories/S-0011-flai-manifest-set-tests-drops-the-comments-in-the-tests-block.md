---
id: S-0011
type: story
nature: remediation
title: flai manifest set tests drops the comments in the tests block
status: done
owner: alex
created: 2026-12-10T21:38:08Z
updated: 2026-12-11T06:26:34Z
transitions:
  - to: ready
    at: 2026-12-10T23:03:07Z
    by: alex
  - to: in-progress
    at: 2026-12-10T23:03:12Z
    by: agent-S-0011
  - to: review
    at: 2026-12-10T23:06:12Z
    by: agent-S-0011
  - to: in-progress
    at: 2026-12-10T23:07:31Z
    by: alex
  - to: review
    at: 2026-12-10T23:08:26Z
    by: agent-S-0011
  - to: in-progress
    at: 2026-12-11T05:11:21Z
    by: alex
  - to: review
    at: 2026-12-11T05:13:04Z
    by: agent-S-0011
  - to: done
    at: 2026-12-11T06:26:34Z
    by: alex
tags: []
topics: [tooling]
touches: [design/issues/I-0005-flai-manifest-set-tests-drops-the-comments-in-the-tests-block.md, design/issues/summary.md]
agent:
  harness: claude-code
usage:
  source: log
  seconds: 338
  priced_by: harness
  turns:
    - day: 2026-12-10
      hand_edits: 2
      work: 20
    - day: 2026-12-11
      hand_edits: 1
      work: 9
  models:
    - model: claude-opus-5-5
      input: 74
      output: 13733
      cache_read: 4048984
      cache_write: 261377
      cost: 3.1758
  strategic:
    - kind: planner
      seconds: 799
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 130
          output: 12897
          cache_read: 7849477
          cache_write: 235292
          cost: 4.2611
    - kind: orchestrator
      seconds: 63
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 59
          output: 377
          cache_read: 1251014
          cache_write: 555018
          cost: 2.0662
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1m
    by: flai
    at: 2026-12-10T21:38:08Z
forecast:
  duration: 5m
  delivery: 2026-12-10T23:14:00Z
  basis: "Its own forecast of 5m; 2nd in the pull order with an in-progress limit of 2, behind S-0010."
  by: flai
  at: 2026-12-10T23:03:02Z
finalized:
  by: alex
  at: 2026-12-10T21:48:20Z
---
# S-0011 flai manifest set tests drops the comments in the tests block

## Goal

This story remediates [I-0005](../../../design/issues/I-0005-flai-manifest-set-tests-drops-the-comments-in-the-tests-block.md), "flai manifest set tests drops the comments in the tests block". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0005 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0005 is closed with `flai issue close I-0005 --reason` saying what fixed it

## Tasks
- T-0040 Add a project rule to edit the manifest's tests block by hand, not with flai manifest set tests
- T-0042 Close I-0005 with its cause, the local rule, and the flai fix it waits on
- T-0043 Remove the tests-block rule and correct I-0005, flai 1.115.60 keeping the comments

## Notes

Cost of delay inputs set by flai from I-0005. time_lost_per_cycle 1m: 1m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-10T20:52:21Z, 0 days before this story; under one cycle counts as one).

### Criterion 1

Met by flai 1.115.60, which keeps the comments: checked on a scratch copy of `system-flow.yaml`, as I-0005 records. 1.115.56 dropped them. No test is kept here, since the code is flai's. The Planning notes below predate that release, and the rule they propose was removed.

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
- 2026-12-10T23:07:31Z: moved to in-progress: Either explain missing criteria to operator or resolve missing check.
- 2026-12-11T05:11:21Z: moved to in-progress: Try again with the latest deployed flai - 1.115.60
