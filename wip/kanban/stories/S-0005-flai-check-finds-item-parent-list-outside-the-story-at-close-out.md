---
id: S-0005
type: story
nature: improvement
title: "flai check finds `item.parent-list` outside the story at close-out"
status: backlog
owner: alex
created: 2026-12-09T17:16:09Z
updated: 2026-12-10T20:46:16Z
transitions: []
tags: []
touches: [wip/kanban/stories/S-0003-install-spire-from-the-maintained-hardened-charts-and-keep-it-on-the-latest.md, design/conventions/git.md, design/issues/I-0002-flai-check-finds-item-parent-list-outside-the-story-at-close-out.md, design/issues/summary.md]
agent:
  harness: claude-code
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 9
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 5
          output: 912
          cache_read: 164335
          cache_write: 4344
          cost: 0.0859
    - kind: orchestrator
      seconds: 14
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 18
          output: 179
          cache_read: 554206
          cache_write: 77468
          cost: 0.6118
forecast:
  duration: 1h
  delivery: 2026-12-10T22:03:00Z
  basis: "Its own forecast of 1h; 1st in the pull order with an in-progress limit of 2, with nothing ahead of it."
  by: flai
  at: 2026-12-10T20:35:37Z
finalized:
  by: alex
  at: 2026-12-10T20:46:16Z
---
# S-0005 flai check finds `item.parent-list` outside the story at close-out

## Goal

This story remediates [I-0002](../../../design/issues/I-0002-flai-check-finds-item-parent-list-outside-the-story-at-close-out.md), "flai check finds `item.parent-list` outside the story at close-out". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0002 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0002 is closed with `flai issue close I-0002 --reason` saying what fixed it

## Tasks
- T-0020 Restore S-0003's task list so flai check reports no item.parent-list
- T-0021 Add a project rule that the main checkout is never stashed or switched while flai holds wip changes
- T-0022 Close I-0002 with the cause and what fixed it

## Notes

### Planning

Cause, from I-0002's one instance and the git history. S-0003's planner wrote T-0001 to T-0004 and listed them under S-0003's `## Tasks` in the main checkout, uncommitted, as flai leaves `wip/`. At 2026-12-09T16:52:55Z a `git stash` in the main checkout (commit `ceb40e2`, "WIP on chore/flai-import-docs") took the tracked changes to S-0003's file, its task list among them, while the untracked task files stayed. The planner's log records it: "the main checkout changed under me and my plan is no longer on disk". S-0003 has had four children and an empty `## Tasks` since, so every close-out notes `item.parent-list` outside its story. flai has no `--fix` for this rule. The same stash also holds lost changes to S-0001, TH-0001, and `wip/agents/index.md`; restoring them is the operator's, raised on the plan thread, not this story's.

Proposed fix: restore S-0003's list through flai, add a project rule to `design/conventions/git.md` so the main checkout is never stashed or switched while flai holds uncommitted `wip/` changes, then close I-0002. No Go test fits: the defect is in work-item data and an operator act, not kluster's code. The reproduction is `flai check --strict` in the main checkout, which reports the four findings today and none after.

Touches:

| Path | Source | Why |
|------|--------|-----|
| `wip/kanban/stories/S-0003-install-spire-from-the-maintained-hardened-charts-and-keep-it-on-the-latest.md` | design (I-0002's instance) | its `## Tasks` list is restored |
| `design/conventions/git.md` | layout | the project rule goes under its `## Project additions` |
| `design/issues/I-0002-flai-check-finds-item-parent-list-outside-the-story-at-close-out.md` | declared by criterion 2 | `flai issue close` writes it |
| `design/issues/summary.md` | co-change | `flai issue close` regenerates it |

`flai touches suggest S-0005` listed nothing: the story declared no touches. No folder touch.

No `after`: S-0005 reads nothing another open story writes.

Forecast: 1h, `flai forecast`'s planning default, kept. The three tasks are a flai edit, one convention paragraph, and an issue close.

Cost of delay: not written. The story has no inputs and no epic; TH-0008 asks the operator for them.
