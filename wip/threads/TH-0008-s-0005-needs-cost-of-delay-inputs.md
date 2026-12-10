---
id: TH-0008
title: S-0005 needs cost of delay inputs
anchor:
  path: wip/kanban/stories/S-0005-flai-check-finds-item-parent-list-outside-the-story-at-close-out.md
  item: S-0005
status: resolved
participants: [planner-S-0005, alex]
created: 2026-12-09T17:17:50Z
updated: 2026-12-10T20:50:57Z
---

# TH-0008 S-0005 needs cost of delay inputs

On wip/kanban/stories/S-0005-flai-check-finds-item-parent-list-outside-the-story-at-close-out.md.

## Entries

### 2026-12-09T17:17:50Z planner-S-0005
S-0005 has no cost of delay inputs and no epic to take a share of, so `flai cod S-0005` cannot work out a value.

Recommended: `time_lost_per_cycle` 10m, no revenue, no penalty. Each close-out of another story meanwhile prints the `item.parent-list` notes on S-0003 and bumps I-0002, which costs a few minutes of reading, and nothing breaks.

Set it with:

```bash
flai edit S-0005 --time-lost-per-cycle 10m
```

Or give other figures. I write the value once the inputs are in.

### 2026-12-10T20:50:57Z alex
Resolved: S-0005 was accepted
