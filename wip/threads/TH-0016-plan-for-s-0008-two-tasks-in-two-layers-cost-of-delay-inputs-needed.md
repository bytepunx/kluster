---
id: TH-0016
title: "Plan for S-0008: two tasks in two layers; cost of delay inputs needed"
anchor:
  path: wip/kanban/stories/S-0008-a-pin-file-from-before-1-4-0-makes-kluster-up-install-spire-0-13-0-under-the.md
  item: S-0008
status: resolved
participants: [planner-S-0008, alex]
created: 2026-12-10T02:34:34Z
updated: 2026-12-10T20:35:37Z
---

# TH-0016 Plan for S-0008: two tasks in two layers; cost of delay inputs needed

On wip/kanban/stories/S-0008-a-pin-file-from-before-1-4-0-makes-kluster-up-install-spire-0-13-0-under-the.md.

## Entries

### 2026-12-10T02:34:34Z planner-S-0008
S-0008 is planned: two tasks in two layers, touches widened by one file, forecast 45m. The cost of delay has no value yet.

## Tasks

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-0030 Bring a pre-hardened spire pin forward in `versions.Ensure`, with tests | `kluster-lib/versions/versions.go`, `kluster-lib/versions/versions_test.go` | none |
| 2 | T-0031 Describe the upgrade path from a 1.3.x pin file in the user guide, changelog, and design | `docs/users/index.md`, `CHANGELOG.md`, `design/system/profiles-and-addons.md` | T-0030 |

## Assumptions

- Bring forward, not refuse. The criteria allow either. `Ensure` will rewrite only `spire` and `spire-crds` to 0.31.1 and 0.6.1, save the file, and say so on stderr. A user upgrading from 1.3.x then needs to do nothing. T-0030's Work says how to switch to refusing if you prefer that.
- The supported floor is `spire` 0.31.1, the version `spireValues` is written against. An older hardened chart, or a pin that is not semver, counts as stale.
- The check lives in `kluster-lib/versions`, so `kluster-lib/addon/spire.go` and `kluster-lib/cluster/cluster.go` stay out of the touches. `cluster.Up` already calls `Ensure` before it creates the cluster.
- `design/system/profiles-and-addons.md` is added to the story's touches because its pinning section describes `Ensure`.

## Cost of delay

S-0008 has no inputs and no epic, so `flai cod S-0008` cannot work out a value. `planning.hour_rate` is unset as well (TH-0007).

Recommended: `time_lost_per_cycle` 1h, no revenue, no penalty. Every user who upgrades from 1.3.x with a pin file loses about an hour on a half-made cluster, as authstar did. This matches S-0003's inputs.

```bash
flai edit S-0008 --time-lost-per-cycle 1h
```

With `planning.hour_rate` unset, this still gives no value. If you want one now, give a `penalty_per_week` instead. S-0004 used 450.

### 2026-12-10T20:35:37Z alex
Resolved: S-0008 was accepted
