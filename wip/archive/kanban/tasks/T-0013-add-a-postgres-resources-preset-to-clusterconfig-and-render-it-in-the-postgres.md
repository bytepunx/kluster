---
id: T-0013
type: task
nature: feature
title: Add a Postgres resources preset to ClusterConfig and render it in the postgres addon
status: done
parent: S-0004
owner: alex
created: 2026-12-09T17:03:46Z
updated: 2026-12-09T17:21:37Z
transitions:
  - to: ready
    at: 2026-12-09T17:16:43Z
    by: agent-S-0004
  - to: in-progress
    at: 2026-12-09T17:16:43Z
    by: agent-S-0004
  - to: done
    at: 2026-12-09T17:21:37Z
    by: agent-S-0004
stream: S-0004
tags: [kluster-lib, go]
touches: [kluster-lib/provider/provider.go, kluster-lib/cluster/cluster.go, kluster-lib/addon/postgres.go, kluster-lib/addon/postgres_test.go]
usage:
  source: log
  seconds: 294
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 10
      output: 1478
      cache_read: 688789
      cache_write: 9396
      cost: 0.2377
---
# T-0013 Add a Postgres resources preset to ClusterConfig and render it in the postgres addon

## Work

- Add a `PostgresResourcesPreset string` field to `provider.ClusterConfig` in `kluster-lib/provider/provider.go`, with a validator that accepts the Bitnami chart's presets: `nano`, `micro`, `small`, `medium`, `large`, `xlarge`, `2xlarge`, and `none`. An empty value means the chart's own default.
- Call the validator from `Cluster.Up` in `kluster-lib/cluster/cluster.go` before any cluster is created, so a bad value fails fast with the list of valid presets.
- In `kluster-lib/addon/postgres.go`, build the Helm values from `h.Config`: when the preset is set, write `primary.resourcesPreset` with it; otherwise leave the values as they are today.
- Add `kluster-lib/addon/postgres_test.go`, testing the rendered values with and without a preset, and the validator with a valid and an invalid value.

Waits for nothing: this is the library change the CLI and docs build on.

## Done when

- `go test ./...` in `kluster-lib` passes, the new tests included.
- An unset preset renders the same values as before.
- An invalid preset makes `Cluster.Up` return an error naming the valid presets before a cluster is created.

## Notes
