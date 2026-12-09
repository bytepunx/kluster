---
id: S-0004
type: story
nature: improvement
title: Postgres should allow configuration parameters
status: backlog
owner: alex
created: 2026-12-09T17:02:37Z
updated: 2026-12-09T17:03:56Z
transitions: []
tags: [kluster, kluster-lib]
touches: [kluster, kluster-lib, kluster-lib/provider/provider.go, kluster-lib/cluster/cluster.go, kluster-lib/addon/postgres.go, kluster-lib/addon/postgres_test.go, kluster/cmd/up.go, docs/users/index.md, design/system/profiles-and-addons.md]
agent:
  harness: claude-code
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 91
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 44
          output: 11146
          cache_read: 1812302
          cache_write: 73661
          cost: 1.3734
    - kind: orchestrator
      seconds: 13
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 15
          output: 114
          cache_read: 425570
          cache_write: 69522
          cost: 0.4818
cost_of_delay:
  inputs:
    penalty_per_week: 450
    by: alex
    at: 2026-12-09T17:02:37Z
  value: 450
  by: planner-S-0004
  at: 2026-12-09T17:03:35Z
forecast:
  duration: 2h
  delivery: 2026-12-09T20:58:00Z
  basis: "No done stories with usage yet; the 1h default raised to 2h for three tasks across both Go modules and the user docs, delivered behind S-0002, S-0003 and S-0001 in the pull order."
  by: planner-S-0004
  at: 2026-12-09T17:03:35Z
---
# S-0004 Postgres should allow configuration parameters

## Goal

Some uses of kluster (authstar) run into flakiness in integration tests using kluster due to its bitnami/postgres image's default nano profile limits. Kluster should allow profiles to supply their own sizing argument so that clusters created can serve their purpose rather than crashing due to timeouts caused by an under-specified postgres profile.

## Acceptance criteria
- [ ] Projects using kluster can provide their own profile sizing parameter for the postgres instance they get
- [ ] The size options are documented throughout documentation and examples

## Tasks
- T-0013 Add a Postgres resources preset to ClusterConfig and render it in the postgres addon
- T-0014 Add the --postgres-preset flag and postgres-preset kluster.yaml key to kluster up
- T-0015 Document the Postgres resources preset in the users guide and the design

## Notes

### Planning

Touches, and where each came from:

| Touch | Source | Why |
|-------|--------|-----|
| `kluster`, `kluster-lib` | declared | The operator's own touches, kept. They name the two sub-projects; the files below narrow them. |
| `kluster-lib/provider/provider.go` | layout | `ClusterConfig` lives here; it gains the Postgres resources preset field and its validation. |
| `kluster-lib/cluster/cluster.go` | layout | `Cluster.Up` validates the preset before any cluster is created. |
| `kluster-lib/addon/postgres.go` | design, layout | The `postgres` addon renders `primary.resourcesPreset` into its Helm values (`design/system/profiles-and-addons.md` § `postgres` and `clickhouse`). |
| `kluster-lib/addon/postgres_test.go` | layout | New unit test of the rendered values. |
| `kluster/cmd/up.go` | layout | The `--postgres-preset` flag and the `postgres-preset` key of `kluster.yaml`, read through `stringFlag`. |
| `docs/users/index.md` | criteria | The `kluster.yaml` example, the `authstar` profile section, and the `kluster up` flag table (criterion 2). |
| `design/system/profiles-and-addons.md` | design | The `postgres` addon section states the preset and its default. |

`flai touches suggest` listed only repository-wide files (`design/checklist.md`, `CLAUDE.md`, the CI workflows) that co-changed with the two sub-projects; none is changed by this story, so none is predicted.

The story keeps the folder-like touches `kluster` and `kluster-lib` only because the operator declared them; every file the tasks change is named above.

Figures:

- Forecast: `flai forecast` gave 1h, the project default for lack of done stories with usage. Raised to 2h: three tasks across both Go modules, a new test, and the user and design docs. Delivery moved one hour later to match, at 2026-12-09T20:58:00Z.
- Cost of delay: `flai cod` gave 450.00 USD a week from the operator's penalty of 450 USD a week and no revenue. The value stands at 450.

No `after`: the story reads nothing another open story writes.
