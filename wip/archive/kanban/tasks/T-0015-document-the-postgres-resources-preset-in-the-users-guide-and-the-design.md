---
id: T-0015
type: task
nature: feature
title: Document the Postgres resources preset in the users guide and the design
status: done
parent: S-0004
owner: alex
created: 2026-12-09T17:03:56Z
updated: 2026-12-09T17:34:01Z
transitions:
  - to: ready
    at: 2026-12-09T17:33:00Z
    by: agent-S-0004
  - to: in-progress
    at: 2026-12-09T17:33:00Z
    by: agent-S-0004
  - to: done
    at: 2026-12-09T17:34:01Z
    by: agent-S-0004
stream: S-0004
tags: [kluster, kluster-lib, docs]
touches: [docs/users/index.md, design/system/profiles-and-addons.md, README.md, CLAUDE.md]
after: [T-0014, T-0023]
usage:
  source: log
  seconds: 61
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 21
      output: 3157
      cache_read: 1470768
      cache_write: 20063
      cost: 0.5075
---
# T-0015 Document the Postgres resources preset in the users guide and the design

## Work

- In `docs/users/index.md`:
  - add `postgres-preset` to the `kluster.yaml` example under Project config file;
  - add `--postgres-preset` to the `kluster up` flag table, with its default (the chart's own, `nano`) and the valid presets;
  - in the `authstar` profile section, say that Postgres runs on the chart's smallest preset by default and show how to raise it, with `--postgres-preset small` and the `kluster.yaml` key.
- In `design/system/profiles-and-addons.md` § `postgres` and `clickhouse`, state that the addon sets `primary.resourcesPreset` from `ClusterConfig.PostgresResourcesPreset`, validated in `kluster-lib`, and the chart's default when unset. Bump `updated` on both files.

Waits for T-0014, so the guide documents the flag and key as built.

## Done when

- Every place above names the preset option, its valid values, and its default.
- The project's markdown lint passes on both files.

## Notes
