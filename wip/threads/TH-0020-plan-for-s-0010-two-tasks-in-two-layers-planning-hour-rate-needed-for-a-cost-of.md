---
id: TH-0020
title: "Plan for S-0010: two tasks in two layers; planning.hour_rate needed for a cost of delay"
anchor:
  path: wip/kanban/stories/S-0010-flai-test-on-a-go-path-starts-the-cluster-tier-s-real-k3d-cluster.md
  item: S-0010
status: resolved
participants: [planner-S-0010, alex]
created: 2026-12-10T21:39:35Z
updated: 2026-12-10T23:06:47Z
---

# TH-0020 Plan for S-0010: two tasks in two layers; planning.hour_rate needed for a cost of delay

On wip/kanban/stories/S-0010-flai-test-on-a-go-path-starts-the-cluster-tier-s-real-k3d-cluster.md.

## Entries

### 2026-12-10T21:39:35Z planner-S-0010
S-0010 is planned: two tasks in two layers, forecast 10m. The cost of delay has no value yet.

This is its first plan. The start prompt said it was planned before and that you wrote on a thread `asked`, but no such thread exists. If you asked for something specific, write it here.

## Cost of delay

Recommended: set `planning.hour_rate` to what an hour of work costs you in USD, or 100 if you have no figure. At 100, this story's 3m per week comes to about 5 USD a week. TH-0007 asked the same and closed unanswered.

```bash
flai manifest set planning.hour_rate=100
```

Alternative: leave it unset. S-0010 then has no value, and you can still finalize it and move it to ready yourself.

## The fix

Add `all_only: true` to the `cluster` tier and keep its `paths`. `flai test` on a Go path then skips the cluster. Entering review and acceptance still run it for a story that changes Go code.

## Tasks

| Layer | Task | After |
|-------|------|-------|
| 1 | T-0039 Mark the `cluster` tier `all_only`, prove it with `flai test`, update the contributors guide | none |
| 2 | T-0041 Close I-0004 | T-0039 |

## Assumptions

- Review and acceptance keep the cluster test. I read this in flai's source and manual, and did not run it. This story changes no Go code, so its own review will not show it; the next Go story's will.
- The reproducing test is `flai test` on a Go file. A Go test does not fit, because the cause is in the manifest.
- `flai test --at ci` still runs the cluster tier, as it does today.

I propose no split, merge, or drop.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-10T23:06:47Z alex
Resolved: S-0010 was accepted
