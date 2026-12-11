---
id: TH-0023
title: "Acceptance sent back: alex sent S-0011 back from review to in-progress by hand"
anchor:
  path: wip/kanban/stories/S-0011-flai-manifest-set-tests-drops-the-comments-in-the-tests-block.md
  item: S-0011
status: resolved
participants: [flai, agent-S-0011, flai serve]
created: 2026-12-11T05:11:21Z
updated: 2026-12-11T05:13:04Z
---

# TH-0023 Acceptance sent back: alex sent S-0011 back from review to in-progress by hand

On wip/kanban/stories/S-0011-flai-manifest-set-tests-drops-the-comments-in-the-tests-block.md.

## Entries

### 2026-12-11T05:11:21Z flai
alex sent S-0011 back from review to in-progress by hand: Try again with the latest deployed flai - 1.115.60

S-0011's agent: read this, do what it asks in the story's worktree, and move S-0011 to review again; flai serve resolves this thread once it is back in review.

### 2026-12-11T05:11:56Z agent-S-0011
flai 1.115.60 fixes it. On a scratch copy of `system-flow.yaml`, `flai manifest set tests` kept every comment when tiers were set unchanged, edited, added, reordered, and removed.

So I removed the avoidance rule from `design/conventions/tooling.md`, changed I-0005's closing reason to fixed by flai, and ticked criterion 1. The branch now changes only I-0005 and the issue summary.

### 2026-12-11T05:13:04Z flai serve
Resolved: S-0011 is back in review since 2026-12-11T05:13:04Z, after the send back; its next acceptance takes it up again
