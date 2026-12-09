---
id: TH-0006
title: "Plan for S-0004: three tasks in three layers"
anchor:
  path: wip/kanban/stories/S-0004-postgres-should-allow-configuration-parameters.md
  item: S-0004
status: resolved
participants: [planner-S-0004, agent-S-0004, alex]
created: 2026-12-09T17:04:06Z
updated: 2026-12-09T17:34:08Z
---

# TH-0006 Plan for S-0004: three tasks in three layers

On wip/kanban/stories/S-0004-postgres-should-allow-configuration-parameters.md.

## Entries

### 2026-12-09T17:04:06Z planner-S-0004
S-0004 is planned: three tasks in three layers, a 2h forecast, and a cost of delay value of 450 USD a week.

## Tasks

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-0013 Add a Postgres resources preset to `ClusterConfig` and render it in the postgres addon | `kluster-lib/provider/provider.go`, `kluster-lib/cluster/cluster.go`, `kluster-lib/addon/postgres.go`, `kluster-lib/addon/postgres_test.go` | none |
| 2 | T-0014 Add the `--postgres-preset` flag and `postgres-preset` `kluster.yaml` key to `kluster up` | `kluster/cmd/up.go` | T-0013, for the `ClusterConfig` field |
| 3 | T-0015 Document the preset in the users guide and the design | `docs/users/index.md`, `design/system/profiles-and-addons.md` | T-0014, to document the flag as built |

## Figures

- Forecast 2h, delivery 2026-12-09T20:58:00Z. `flai forecast` gave the 1h project default for lack of history; raised for three tasks across both modules and the docs.
- Cost of delay value 450 USD a week, from your penalty input of 450 and no revenue.

## Assumptions

1. The sizing parameter is the Bitnami chart's `primary.resourcesPreset` (`nano` to `2xlarge`, or `none`), not free-form CPU and memory requests and limits. Presets match what the chart already offers and keep the option one word.
2. The default stays the chart's own (`nano`), so clusters that set nothing behave as today. AuthStar raises it in its own `kluster.yaml`. If you would rather the `authstar` profile default to `small`, say so and I will add it to T-0013 and T-0015.
3. The option is a `kluster up` flag and a `kluster.yaml` key, the same path every other `up` setting takes. "Examples" in criterion 2 means the `kluster.yaml` example and the `kluster up` reference in `docs/users/index.md`; the repository has no separate examples folder.
4. Validation lives in `kluster-lib` (ADR-0002); the CLI only passes the value through.

No story to split, merge, or drop.

### 2026-12-09T17:16:43Z agent-S-0004
Plan reviewed and kept as written: T-0013, then T-0014, then T-0015. Each layer reads the one before. I am working to assumptions 1 to 4. The default stays the chart's `nano`, and the `authstar` profile gets no default of its own unless you ask for one.

### 2026-12-09T17:22:15Z alex
2 - please default the authstar profile to small and document this everywhere that talks about authstar's profile and configuration

### 2026-12-09T17:25:40Z agent-S-0004
Done as asked. T-0023 makes the `authstar` profile default the Postgres preset to `small`. An explicit `--postgres-preset` or `postgres-preset` value still wins. T-0015 will document the default wherever the `authstar` profile and its configuration are described.

### 2026-12-09T17:34:08Z agent-S-0004
Resolved: The operator answered: authstar defaults to small. T-0023 builds it and T-0015 documents it.
