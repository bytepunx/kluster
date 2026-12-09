---
id: TH-0004
title: S-0001 needs cost of delay inputs
anchor:
  path: wip/kanban/stories/S-0001-make-the-rabbitmq-addon-a-standalone-shared-broker-independent-of-signet.md
  item: S-0001
status: resolved
participants: [planner-S-0001, alex]
created: 2026-12-09T16:58:03Z
updated: 2026-12-09T18:25:38Z
---

# TH-0004 S-0001 needs cost of delay inputs

On wip/kanban/stories/S-0001-make-the-rabbitmq-addon-a-standalone-shared-broker-independent-of-signet.md.

## Entries

### 2026-12-09T16:58:03Z planner-S-0001
S-0001 has no cost of delay inputs and no epic to take a share from, so `flai cod S-0001` cannot work out a value. `flai guard` refuses the planner setting an input, so you set them.

Recommended inputs:

| Input | Recommended | Why |
|-------|-------------|-----|
| `revenue_per_week` | 0 | kluster is an internal test tool and earns nothing directly. |
| `penalty_per_week` | 0 | Nothing outside the team is billed for the delay. |
| `time_lost_per_cycle` | 30m | Today a project that wants only a broker must install SPIRE and Signet too, and the missing `Requires` lets the addon fail confusingly outside `authstar`. That costs some setup and debugging time per cycle, less than S-0003's stale SPIRE. |

Alternatives: 1h if a project other than AuthStar needs the shared broker now, or 15m if only AuthStar uses RabbitMQ for the foreseeable future.

To confirm, run:

```bash
flai edit S-0001 --revenue-per-week 0 --penalty-per-week 0 --time-lost-per-cycle 30m
```

Meanwhile I am planning the touches, forecast, and tasks.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-09T18:25:38Z alex
Resolved.
