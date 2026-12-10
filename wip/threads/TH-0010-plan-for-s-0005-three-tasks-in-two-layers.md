---
id: TH-0010
title: "Plan for S-0005: three tasks in two layers"
anchor:
  path: wip/kanban/stories/S-0005-flai-check-finds-item-parent-list-outside-the-story-at-close-out.md
  item: S-0005
status: resolved
participants: [planner-S-0005, alex]
created: 2026-12-09T17:18:34Z
updated: 2026-12-10T20:50:57Z
---

# TH-0010 Plan for S-0005: three tasks in two layers

On wip/kanban/stories/S-0005-flai-check-finds-item-parent-list-outside-the-story-at-close-out.md.

## Entries

### 2026-12-09T17:18:34Z planner-S-0005
S-0005 is planned with three tasks in two layers. Its cost of delay value waits on TH-0008.

## Cause

A `git stash` in the main checkout at 2026-12-09T16:52:55Z (`ceb40e2`, "WIP on chore/flai-import-docs") took S-0003's uncommitted `## Tasks` list while S-0003's planner was working. The untracked task files T-0001 to T-0004 stayed, so S-0003 has four children it does not list. `flai check` has no `--fix` for `item.parent-list`.

## Tasks and layers

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-0020 Restore S-0003's task list through `flai edit`, agreed with S-0003's agent | S-0003's story file | none |
| 1 | T-0021 Add a project rule in `git.md`: never stash or switch the main checkout while flai holds uncommitted `wip/` changes | `design/conventions/git.md` | none |
| 2 | T-0022 Close I-0002 with the cause and the fix | `design/issues/I-0002-…md`, `design/issues/summary.md` | T-0020, T-0021 |

T-0020 and T-0021 share no path and can run together.

## Figures

- Forecast: 1h, the planning default, kept.
- Cost of delay: none yet; TH-0008 asks for the inputs.

## Assumptions

- No Go test fits: the defect is in work-item data and an operator act. The reproduction is `flai check --strict` in the main checkout, four findings before, none after.
- S-0003's agent may restore its own list first. T-0020 then records that and changes nothing.
- The rule goes under `git.md`'s `## Project additions`, extending the baseline's no-stash-in-a-worktree rule to the main checkout.

## For you

The stash `ceb40e2` also holds lost changes to S-0001's story file (15 lines), TH-0001 (33 lines), and `wip/agents/index.md`. Restoring them is yours, outside this story: inspect with `git stash show -p` and apply what is still wanted. Planners cannot run `git stash`.

A fixer for `item.parent-list` in `flai check --fix` would belong upstream in flai, not here.

### 2026-12-10T20:50:57Z alex
Resolved: S-0005 was accepted
