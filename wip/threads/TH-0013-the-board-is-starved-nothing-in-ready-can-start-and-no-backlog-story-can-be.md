---
id: TH-0013
title: "The board is starved: nothing in ready can start and no backlog story can be promoted"
anchor:
  path: wip/kanban/board.md
status: open
participants: [flai serve]
created: 2026-12-09T18:19:56Z
updated: 2026-12-09T18:19:56Z
---

# TH-0013 The board is starved: nothing in ready can start and no backlog story can be promoted

On wip/kanban/board.md.

## Entries

### 2026-12-09T18:19:56Z flai serve
No story in ready can start, no backlog story can be promoted, and 1 in-progress lane stands idle. flai serve adds an entry here when the list below changes, at most once every 15 minutes, and resolves this thread once a story has been able to start, or be promoted, for 15 minutes.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set one in a shell on the host with `flai serve notify set --url <webhook>` or `flai serve notify set --command <command>`.

Each backlog story, in the pull order, and the decision it waits on:

- S-0005 flai check finds `item.parent-list` outside the story at close-out: a draft; finalize it. It waits on TH-0008 S-0005 needs cost of delay inputs and TH-0010 Plan for S-0005: three tasks in two layers.
- S-0006 The manifest declares no lint tier, so flai test and the close-out never run make lint: a draft; finalize it. It waits on TH-0007 S-0006 needs planning.hour_rate to work out its cost of delay and TH-0009 Plan for S-0006: four tasks in three layers.
