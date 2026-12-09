---
id: T-0023
type: task
nature: feature
title: Default the authstar profile's Postgres preset to small
status: done
parent: S-0004
owner: alex
created: 2026-12-09T17:25:30Z
updated: 2026-12-09T17:32:57Z
transitions:
  - to: ready
    at: 2026-12-09T17:25:39Z
    by: agent-S-0004
  - to: in-progress
    at: 2026-12-09T17:25:39Z
    by: agent-S-0004
  - to: done
    at: 2026-12-09T17:32:57Z
    by: agent-S-0004
stream: S-0004
tags: []
touches: [kluster-lib/profile/profile.go, kluster-lib/profile/authstar.go, kluster-lib/profile/defaults_test.go, kluster-lib/cluster/cluster.go, kluster-lib/cluster/cluster_test.go]
after: [T-0014]
usage:
  source: log
  seconds: 438
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 18
      output: 2754
      cache_read: 1283094
      cache_write: 17503
      cost: 0.4428
---
# T-0023 Default the authstar profile's Postgres preset to small

## Work

- Add an optional `ConfigDefaulter` interface to `kluster-lib/profile/profile.go`: a profile that implements it fills the `ClusterConfig` fields the caller left unset.
- `AuthStarProfile` implements it and sets `PostgresResourcesPreset` to `small` when it is empty (operator, TH-0006).
- `Cluster.Up` applies each resolved profile's defaults in profile order, then validates, before anything is created; an explicit flag or `kluster.yaml` value wins.
- Test it in `kluster-lib/profile/defaults_test.go`.

Waits for T-0014, which closed the layer before it; T-0015 waits for this task to document the default as built.

## Done when

- `kluster up --profile authstar` with no preset renders `primary.resourcesPreset: small`; an explicit preset, `none` included, is kept.
- Profiles other than `authstar` keep the chart's default.
- `flai test` on the changed paths passes.

## Notes
