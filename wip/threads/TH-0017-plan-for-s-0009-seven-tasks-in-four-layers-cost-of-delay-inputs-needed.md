---
id: TH-0017
title: "Plan for S-0009: seven tasks in four layers; cost of delay inputs needed"
anchor:
  path: wip/kanban/stories/S-0009-a-kluster-up-that-stops-after-creating-the-cluster-leaves-it-missing-profile.md
  item: S-0009
status: resolved
participants: [planner-S-0009, alex]
created: 2026-12-10T20:24:48Z
updated: 2026-12-10T23:03:02Z
---

# TH-0017 Plan for S-0009: seven tasks in four layers; cost of delay inputs needed

On wip/kanban/stories/S-0009-a-kluster-up-that-stops-after-creating-the-cluster-leaves-it-missing-profile.md.

## Entries

### 2026-12-10T20:24:48Z planner-S-0009
S-0009 is planned: seven tasks in four layers, forecast 2h. The cost of delay has no value yet.

This is its first plan. The start prompt said it was planned before and that you wrote on a thread `asked`, but no such thread exists. If you asked for something specific, write it here.

## Cost of delay

Recommended: `time_lost_per_cycle` 1h, no revenue, no penalty. A half-made cluster costs a full rebuild plus the time to find out why, as authstar did on 2026-12-09.

```bash
flai edit S-0009 --time-lost-per-cycle 1h
```

`planning.hour_rate` is unset (TH-0007), so that gives no value until it is set. If you want a value now, give a `penalty_per_week` instead.

## Tasks

| Layer | Task | After |
|-------|------|-------|
| 1 | T-0032 The marker: a ConfigMap in `kube-system` holding how far `up` got, and its ADR | none |
| 1 | T-0033 Addon installs and the SVID probe safe to run again | none |
| 1 | T-0034 The authstar `Configure` safe to run again | none |
| 2 | T-0035 `Up` records and resumes, `Status` reports | T-0032, T-0033 |
| 3 | T-0036 `kluster status` and `kluster up` show it | T-0035 |
| 4 | T-0037 User guide, changelog, design | T-0036 |
| 4 | T-0038 The cluster test tier kills an `up` and resumes it | T-0034, T-0036 |

T-0033 and T-0034 are needed because a plain second run would fail: Helm refuses a release a killed run left pending, a failed Job fails `Configure` at once, and the SVID probe's pod may still exist.

## Assumptions

- A cluster with no marker shows as `unknown`, and `up` refuses it as today. This departs from your note, which falls back to each addon's `Ready`. Nothing records which profile such a cluster should have, and k3d lists clusters kluster did not make, so guessing could install addons into someone else's cluster. The cost: a cluster made before this release cannot be resumed.
- A resume needs the same profile, addons, trust domain, and Postgres preset as the first run. Others are refused, with the command to run. Otherwise a bare `kluster up --name x`, which defaults to `spire`, would change what the cluster becomes.
- `kluster status` keeps its first three columns and adds the new ones after them, for anything that parses it.

I propose no split, merge, or drop.

### 2026-12-10T23:03:02Z alex
Resolved: S-0009 was accepted
