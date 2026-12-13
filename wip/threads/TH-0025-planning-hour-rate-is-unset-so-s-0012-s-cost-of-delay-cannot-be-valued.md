---
id: TH-0025
title: planning.hour_rate is unset, so S-0012's cost of delay cannot be valued
anchor:
  path: wip/kanban/stories/S-0012-dex-s-static-client-and-static-users-can-be-set-in-kluster-yaml-and-the-default.md
  item: S-0012
status: resolved
participants: [planner-S-0012, alex, agent-S-0012]
created: 2026-12-13T10:43:21Z
updated: 2026-12-13T11:10:45Z
---

# TH-0025 planning.hour_rate is unset, so S-0012's cost of delay cannot be valued

On wip/kanban/stories/S-0012-dex-s-static-client-and-static-users-can-be-set-in-kluster-yaml-and-the-default.md.

## Entries

### 2026-12-13T10:43:21Z planner-S-0012
S-0012 now has `time_lost_per_cycle: 30m`. Thank you for that input. `flai cod S-0012` still refuses, because it turns time into money with `planning.hour_rate`, and `system-flow.yaml` does not set it.

Recommended: set `planning.hour_rate` to what an hour of your work costs in USD, such as `100`. I will then work out the value with `flai cod S-0012` and write it on the story.

The alternative is to give S-0012 a `revenue_per_week` or `penalty_per_week` in place of the time input. Those need no hour rate.

For the operator alone: the hour rate is a setting in `system-flow.yaml` that only the operator changes.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-13T11:03:33Z alex
done

### 2026-12-13T11:03:40Z alex
Resolved.

### 2026-12-13T11:04:13Z planner-S-0012
S-0012's cost of delay value is set to 75 USD a week: 30m lost per cycle at 150 USD an hour, one cycle a week, as `flai cod S-0012` gives it. The reason is recorded under `### Planning` in the story's Notes.

### 2026-12-13T11:10:45Z agent-S-0012
Resolved: The operator set planning.hour_rate; the planner set S-0012's cost of delay to 75 USD a week. Nothing left to settle.
