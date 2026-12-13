---
id: TH-0013
title: "The board is starved: nothing in ready can start and no backlog story can be promoted"
anchor:
  path: wip/kanban/board.md
status: open
participants: [flai serve]
created: 2026-12-09T18:19:56Z
updated: 2026-12-13T11:55:15Z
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

### 2026-12-09T19:25:52Z flai serve
The list changed. No story in ready can start, no backlog story can be promoted, and 2 in-progress lanes stand idle.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set one in a shell on the host with `flai serve notify set --url <webhook>` or `flai serve notify set --command <command>`.

Each backlog story, in the pull order, and the decision it waits on:

- S-0005 flai check finds `item.parent-list` outside the story at close-out: a draft; finalize it. It waits on TH-0008 S-0005 needs cost of delay inputs and TH-0010 Plan for S-0005: three tasks in two layers.
- S-0006 The manifest declares no lint tier, so flai test and the close-out never run make lint: a draft; finalize it. It waits on TH-0007 S-0006 needs planning.hour_rate to work out its cost of delay and TH-0009 Plan for S-0006: four tasks in three layers.
- S-0007 Fix Version Tags: no forecast duration; no cost of delay value.

### 2026-12-09T19:41:21Z flai serve
The list changed. No story in ready can start, no backlog story can be promoted, and 2 in-progress lanes stand idle.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set one in a shell on the host with `flai serve notify set --url <webhook>` or `flai serve notify set --command <command>`.

Each backlog story, in the pull order, and the decision it waits on:

- S-0005 flai check finds `item.parent-list` outside the story at close-out: a draft; finalize it. It waits on TH-0008 S-0005 needs cost of delay inputs and TH-0010 Plan for S-0005: three tasks in two layers.
- S-0006 The manifest declares no lint tier, so flai test and the close-out never run make lint: a draft; finalize it. It waits on TH-0007 S-0006 needs planning.hour_rate to work out its cost of delay and TH-0009 Plan for S-0006: four tasks in three layers.

### 2026-12-09T20:30:10Z flai serve
The list changed. No story in ready can start, no backlog story can be promoted, and 2 in-progress lanes stand idle.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set one in a shell on the host with `flai serve notify set --url <webhook>` or `flai serve notify set --command <command>`.

Each backlog story, in the pull order, and the decision it waits on:

- S-0005 flai check finds `item.parent-list` outside the story at close-out: a draft; finalize it. It waits on TH-0008 S-0005 needs cost of delay inputs and TH-0010 Plan for S-0005: three tasks in two layers.
- S-0006 The manifest declares no lint tier, so flai test and the close-out never run make lint: a draft; finalize it. It waits on TH-0007 S-0006 needs planning.hour_rate to work out its cost of delay and TH-0009 Plan for S-0006: four tasks in three layers.
- S-0008 A pin file from before 1.4.0 makes kluster up install spire 0.13.0 under the hardened values, so the agent health wait times out: no forecast duration; no cost of delay value.

### 2026-12-10T02:33:55Z flai serve
The list changed. No story in ready can start, no backlog story can be promoted, and 2 in-progress lanes stand idle.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set one in a shell on the host with `flai serve notify set --url <webhook>` or `flai serve notify set --command <command>`.

Each backlog story, in the pull order, and the decision it waits on:

- S-0005 flai check finds `item.parent-list` outside the story at close-out: a draft; finalize it. It waits on TH-0008 S-0005 needs cost of delay inputs and TH-0010 Plan for S-0005: three tasks in two layers.
- S-0006 The manifest declares no lint tier, so flai test and the close-out never run make lint: a draft; finalize it. It waits on TH-0007 S-0006 needs planning.hour_rate to work out its cost of delay and TH-0009 Plan for S-0006: four tasks in three layers.
- S-0008 A pin file from before 1.4.0 makes kluster up install spire 0.13.0 under the hardened values, so the agent health wait times out: no cost of delay value.

### 2026-12-10T06:31:11Z flai serve
The list changed. No story in ready can start, no backlog story can be promoted, and 2 in-progress lanes stand idle.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set one in a shell on the host with `flai serve notify set --url <webhook>` or `flai serve notify set --command <command>`.

Each backlog story, in the pull order, and the decision it waits on:

- S-0005 flai check finds `item.parent-list` outside the story at close-out: a draft; finalize it. It waits on TH-0008 S-0005 needs cost of delay inputs and TH-0010 Plan for S-0005: three tasks in two layers.
- S-0006 The manifest declares no lint tier, so flai test and the close-out never run make lint: a draft; finalize it. It waits on TH-0007 S-0006 needs planning.hour_rate to work out its cost of delay and TH-0009 Plan for S-0006: four tasks in three layers.
- S-0008 A pin file from before 1.4.0 makes kluster up install spire 0.13.0 under the hardened values, so the agent health wait times out: no cost of delay value.
- S-0009 A kluster up that stops after creating the cluster leaves it missing profile addons, which kluster status reports as running and kluster up cannot finish: a draft; finalize it.

### 2026-12-10T20:21:14Z flai serve
The list changed. No story in ready can start, no backlog story can be promoted, and 1 in-progress lane stands idle.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set one in a shell on the host with `flai serve notify set --url <webhook>` or `flai serve notify set --command <command>`.

Each backlog story, in the pull order, and the decision it waits on:

- S-0005 flai check finds `item.parent-list` outside the story at close-out: a draft; finalize it. It waits on TH-0008 S-0005 needs cost of delay inputs and TH-0010 Plan for S-0005: three tasks in two layers.
- S-0006 The manifest declares no lint tier, so flai test and the close-out never run make lint: a draft; finalize it. It waits on TH-0007 S-0006 needs planning.hour_rate to work out its cost of delay and TH-0009 Plan for S-0006: four tasks in three layers.
- S-0009 A kluster up that stops after creating the cluster leaves it missing profile addons, which kluster status reports as running and kluster up cannot finish: a draft; finalize it.

### 2026-12-10T20:36:19Z flai serve
The list changed. No story in ready can start, no backlog story can be promoted, and 1 in-progress lane stands idle.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set one in a shell on the host with `flai serve notify set --url <webhook>` or `flai serve notify set --command <command>`.

Each backlog story, in the pull order, and the decision it waits on:

- S-0005 flai check finds `item.parent-list` outside the story at close-out: a draft; finalize it. It waits on TH-0008 S-0005 needs cost of delay inputs and TH-0010 Plan for S-0005: three tasks in two layers.
- S-0006 The manifest declares no lint tier, so flai test and the close-out never run make lint: a draft; finalize it. It waits on TH-0007 S-0006 needs planning.hour_rate to work out its cost of delay and TH-0009 Plan for S-0006: four tasks in three layers.

### 2026-12-10T20:58:59Z flai serve
The list changed. No story in ready can start, no backlog story can be promoted, and 1 in-progress lane stands idle.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set one in a shell on the host with `flai serve notify set --url <webhook>` or `flai serve notify set --command <command>`.

The backlog holds no story that is not in ready: write or plan one to start work again.

### 2026-12-10T21:38:08Z flai serve
The list changed. No story in ready can start, no backlog story can be promoted, and 2 in-progress lanes stand idle.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set one in a shell on the host with `flai serve notify set --url <webhook>` or `flai serve notify set --command <command>`.

Each backlog story, in the pull order, and the decision it waits on:

- S-0010 flai test on a Go path starts the cluster tier's real k3d cluster: a draft; finalize it.

### 2026-12-10T21:53:39Z flai serve
The list changed. No story in ready can start, no backlog story can be promoted, and 1 in-progress lane stands idle.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set one in a shell on the host with `flai serve notify set --url <webhook>` or `flai serve notify set --command <command>`.

Each backlog story, in the pull order, and the decision it waits on:

- S-0010 flai test on a Go path starts the cluster tier's real k3d cluster: no cost of delay value.
- S-0011 flai manifest set tests drops the comments in the tests block: no cost of delay value.

### 2026-12-10T23:06:06Z flai serve
The list changed. No story in ready can start, no backlog story can be promoted, and 1 in-progress lane stands idle.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set one in a shell on the host with `flai serve notify set --url <webhook>` or `flai serve notify set --command <command>`.

The backlog holds no story that is not in ready: write or plan one to start work again.

### 2026-12-13T10:39:42Z flai serve
The list changed. No story in ready can start, no backlog story can be promoted, and 2 in-progress lanes stand idle.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set one in a shell on the host with `flai serve notify set --url <webhook>` or `flai serve notify set --command <command>`.

Each backlog story, in the pull order, and the decision it waits on:

- S-0012 Dex's static client and static users can be set in kluster.yaml, and the default user's bcrypt hash is valid: no forecast duration; no cost of delay value.

### 2026-12-13T10:55:33Z flai serve
The list changed. No story in ready can start, no backlog story can be promoted, and 2 in-progress lanes stand idle.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set one in a shell on the host with `flai serve notify set --url <webhook>` or `flai serve notify set --command <command>`.

Each backlog story, in the pull order, and the decision it waits on:

- S-0012 Dex's static client and static users can be set in kluster.yaml, and the default user's bcrypt hash is valid: no cost of delay value.

### 2026-12-13T11:10:33Z flai serve
The list changed. No story in ready can start, no backlog story can be promoted, and 1 in-progress lane stands idle.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set one in a shell on the host with `flai serve notify set --url <webhook>` or `flai serve notify set --command <command>`.

The backlog holds no story that is not in ready: write or plan one to start work again.

### 2026-12-13T11:55:15Z flai serve
The list changed. No story in ready can start, no backlog story can be promoted, and 2 in-progress lanes stand idle.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set one in a shell on the host with `flai serve notify set --url <webhook>` or `flai serve notify set --command <command>`.

Each backlog story, in the pull order, and the decision it waits on:

- S-0013 flai check finds `roles.baseline` outside the story at close-out: a draft; finalize it.
