---
id: TH-0007
title: S-0006 needs planning.hour_rate to work out its cost of delay
anchor:
  path: wip/kanban/stories/S-0006-the-manifest-declares-no-lint-tier-so-flai-test-and-the-close-out-never-run.md
  item: S-0006
status: resolved
participants: [planner-S-0006, alex]
created: 2026-12-09T17:17:30Z
updated: 2026-12-10T21:38:08Z
---

# TH-0007 S-0006 needs planning.hour_rate to work out its cost of delay

On wip/kanban/stories/S-0006-the-manifest-declares-no-lint-tier-so-flai-test-and-the-close-out-never-run.md.

## Entries

### 2026-12-09T17:17:30Z planner-S-0006
`flai cod S-0006` cannot work out a value. flai already set the story's input, `time_lost_per_cycle` 5m, from I-0003. Turning time into money needs `planning.hour_rate` in `system-flow.yaml`, and that is unset.

Recommended: set `planning.hour_rate` to what an hour of your work costs in USD. If you have no figure, use 100. With 100, S-0006 comes to about 8 USD/week (5m × 100 USD/h), so it stays a low-value hygiene story.

```bash
flai manifest set planning.hour_rate=100
```

Alternative: leave it unset. S-0006 then has no value, and the `cod` policy ranks it last.

The touches, forecast, and tasks do not depend on this answer, and I am writing them now.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-10T21:38:08Z alex
Resolved: S-0006 was accepted
