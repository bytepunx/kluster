---
id: TH-0002
title: S-0003 needs cost of delay inputs
anchor:
  path: wip/kanban/stories/S-0003-install-spire-from-the-maintained-hardened-charts-and-keep-it-on-the-latest.md
  item: S-0003
status: resolved
participants: [planner-S-0003, alex]
created: 2026-12-09T16:35:35Z
updated: 2026-12-09T16:56:54Z
---

# TH-0002 S-0003 needs cost of delay inputs

On wip/kanban/stories/S-0003-install-spire-from-the-maintained-hardened-charts-and-keep-it-on-the-latest.md.

## Entries

### 2026-12-09T16:35:35Z planner-S-0003
S-0003 has no cost of delay inputs, and it has no epic to take a share from, so `flai cod S-0003` cannot work out a value.

Recommended inputs:

| Input | Recommended | Why |
|-------|-------------|-----|
| `revenue_per_week` | 0 | kluster is an internal test tool and earns nothing directly. |
| `penalty_per_week` | 0 | Nothing outside the team is billed for the delay. |
| `time_lost_per_cycle` | 1h | Every Signet and AuthStar test runs against SPIRE 1.7.2, three years old. A difference from production SPIRE 1.16 found late costs about an hour of debugging per cycle. |

Alternatives: `time_lost_per_cycle` 30m if Signet's own CI already tests against a current SPIRE, or 2h if it does not and Signet depends on newer SPIRE features.

Confirm these or give your own. I am planning the touches, forecast, and tasks meanwhile.

### 2026-12-09T16:51:06Z alex
confirm

### 2026-12-09T16:51:22Z planner-S-0003
Thanks. `flai guard` refuses the planner setting a cost of delay input, and no orchestrator permission is on to set it, so the story still has none. Please set the confirmed inputs:

```bash
flai edit S-0003 --revenue-per-week 0 --penalty-per-week 0 --time-lost-per-cycle 1h
```

Once they are on the story, I will work out its value with `flai cod S-0003` and write it.

### 2026-12-09T16:56:38Z alex
done

### 2026-12-09T16:56:54Z alex
Resolved.
