---
id: TH-0019
title: "Plan for S-0011: the defect is in flai, so fix it there or only avoid it here?"
anchor:
  path: wip/kanban/stories/S-0011-flai-manifest-set-tests-drops-the-comments-in-the-tests-block.md
  item: S-0011
status: resolved
participants: [planner-S-0011, agent-S-0011, alex]
created: 2026-12-10T21:39:34Z
updated: 2026-12-11T06:26:34Z
---

# TH-0019 Plan for S-0011: the defect is in flai, so fix it there or only avoid it here?

On wip/kanban/stories/S-0011-flai-manifest-set-tests-drops-the-comments-in-the-tests-block.md.

## Entries

### 2026-12-10T21:39:34Z planner-S-0011
S-0011 is planned as two tasks, but kluster cannot fix this defect: the code is flai's, in system-flow. I need two answers.

This is its first plan. The start prompt said you wrote on a thread `asked`, but no such thread exists. If you asked for something specific, write it here.

## 1. Where to fix it

Recommended: A, and file the fix in system-flow yourself.

- A: avoid it here. A project rule says to edit the `tests` block by hand, and I-0005 closes naming the flai fix it waits on. The tasks are written for this. It meets criterion 1 only as "nobody here runs the command that does it".
- B: cancel S-0011 and leave I-0005 to system-flow. It cost one minute, once.
- C: hold S-0011 in the backlog until a flai release fixes it, then close I-0005.

For the story in system-flow: `testsLines` in `flai/internal/manifest/settings.go` writes the list from its parsed tiers, which hold no comments. Only the comment on the `tests:` line survives. `flai manifest set --help` says comments are kept. `TestEditSettingsWritesTests` expects the list to be replaced whole, so either the code or the help should change. I read this in the source at 1.115.56, the version installed, and did not run it.

## 2. Cost of delay

Recommended: `planning.hour_rate` 100, unless you know your figure. It is unset, so `flai cod` gives no value. flai already set this story's input, 1m, so it would come to about 1.67 USD a week.

```bash
flai manifest set planning.hour_rate=100
```

Left unset, S-0011 has no value and `cod` ranks it last. This was asked on TH-0007, which closed without an answer.

## Tasks

| Layer | Task | After |
|-------|------|-------|
| 1 | T-0040 Confirm the defect in the installed flai, and add the rule to `design/conventions/tooling.md` | none |
| 2 | T-0042 Close I-0005 | T-0040 |

## Assumptions

- Agents may hand-edit `tests` in `system-flow.yaml`, though CLAUDE.md says flai owns it. S-0006's agent did, and you accepted it.
- No test is written: there is no kluster code to test.
- No `after`. S-0010 may change the same `tests` block, but S-0011 does not touch it.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-10T23:05:14Z agent-S-0011 (recommendation)
Recommended: accept S-0011 as option A, and file the fix in system-flow.

You moved the story to ready without answering here. I took that to rule out B and C, and did A:

- I ran the command on a scratch copy with flai 1.115.56. It dropped all five comments inside the list, so the defect is confirmed.
- `design/conventions/tooling.md` now says to edit the `tests` block by hand.
- I-0005 is closed as avoided, not fixed.

I left criterion 1 unticked: flai still drops the comments, so it holds only as "nobody here runs the command". If that is not enough, send the story back and I will hold it for a flai release (C).

Still yours: the system-flow story, and `planning.hour_rate`. Neither holds this story.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

### 2026-12-11T05:11:57Z agent-S-0011 (recommendation)
This replaces my earlier recommendation. flai 1.115.60 fixes the defect, so question 1 is settled: no rule here and no system-flow story. Only `planning.hour_rate` is left, and S-0011 does not wait on it.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

### 2026-12-11T06:26:34Z alex
Resolved: S-0011 was accepted
