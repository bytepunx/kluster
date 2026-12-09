---
id: TH-0001
title: "The board is starved: nothing in ready can start and no backlog story can be promoted"
anchor:
  path: wip/kanban/board.md
status: resolved
participants: [flai serve]
created: 2026-12-09T15:54:56Z
updated: 2026-12-09T17:18:46Z
---

# TH-0001 The board is starved: nothing in ready can start and no backlog story can be promoted

On wip/kanban/board.md.

## Entries

### 2026-12-09T15:54:56Z flai serve
No story in ready can start, no backlog story can be promoted, and 2 in-progress lanes stand idle. flai serve adds an entry here when the list below changes, at most once every 15 minutes, and resolves this thread once a story has been able to start, or be promoted, for 15 minutes.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set one in a shell on the host with `flai serve notify set --url <webhook>` or `flai serve notify set --command <command>`.

The backlog holds no story that is not in ready: write or plan one to start work again.

### 2026-12-09T17:18:46Z flai serve
Resolved: Every in-progress lane is taken, so the board is no longer starved.
