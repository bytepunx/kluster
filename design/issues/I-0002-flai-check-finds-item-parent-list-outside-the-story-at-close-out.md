---
id: I-0002
title: "flai check finds `item.parent-list` outside the story at close-out"
class: efficiency
status: open
count: 2
cost: 3m
first_reported: 2026-12-09T17:06:34Z
last_reported: 2026-12-09T17:25:15Z
updated: 2026-12-09T17:25:15Z
---

# I-0002 flai check finds `item.parent-list` outside the story at close-out

## Description
flai check finds `item.parent-list` outside the story at close-out

## Instances

### 2026-12-09T17:06:34Z
Story: S-0002.
flai check found outside the story:
`wip/kanban/stories/S-0003-install-spire-from-the-maintained-hardened-charts-and-keep-it-on-the-latest.md`: S-0003 does not list child T-0001
`wip/kanban/stories/S-0003-install-spire-from-the-maintained-hardened-charts-and-keep-it-on-the-latest.md`: S-0003 does not list child T-0002
`wip/kanban/stories/S-0003-install-spire-from-the-maintained-hardened-charts-and-keep-it-on-the-latest.md`: S-0003 does not list child T-0003
`wip/kanban/stories/S-0003-install-spire-from-the-maintained-hardened-charts-and-keep-it-on-the-latest.md`: S-0003 does not list child T-0004

### 2026-12-09T17:25:15Z
Story: S-0003.
T-0001's task_done stopped at check: item.parent-list on S-0003, whose ## Tasks the planner left empty. Fixed by listing the four tasks in the story in the main checkout.

## Remediation

Story S-0005 remediates this issue, created from it at 2026-12-09T17:16:09Z.
