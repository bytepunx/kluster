---
id: T-0032
type: task
nature: feature
title: Add the cluster state marker, a ConfigMap holding how far kluster up got
status: done
parent: S-0009
owner: alex
created: 2026-12-10T20:24:00Z
updated: 2026-12-10T20:48:32Z
transitions:
  - to: ready
    at: 2026-12-10T20:36:18Z
    by: agent-S-0009
  - to: in-progress
    at: 2026-12-10T20:36:18Z
    by: agent-S-0009
  - to: done
    at: 2026-12-10T20:48:32Z
    by: agent-S-0009
stream: S-0009
tags: [kluster-lib]
touches: [kluster-lib/cluster/state.go, kluster-lib/cluster/state_test.go, design/adrs/0012-kluster-keeps-a-cluster-s-progress-in-the-cluster-in-a-configmap-in-kube-system.md, design/adrs/README.md, kluster-lib/addon/traefik.go]
usage:
  source: log
  seconds: 734
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 10
      output: 5129
      cache_read: 1087157
      cache_write: 27011
      cost: 0.5176
---
# T-0032 Add the cluster state marker, a ConfigMap holding how far kluster up got

## Work

Record the decision first: `flai adr new --commit`, saying that kluster keeps a cluster's progress in the cluster, in a ConfigMap in `kube-system`, and why not on the host (it goes away with the cluster, and any machine that reaches the cluster reads it).

In a new `kluster-lib/cluster/state.go`, add the marker's type and its read and write over `kubernetes.Interface`, so a fake client can test it. It holds:

- a schema version;
- the `ClusterConfig` that shapes the install, after profile defaults: profiles, addons, trust domain, Postgres preset;
- the resolved addons in install order, each with whether its `Install` returned and whether its `Ready` passed;
- the profiles in order, each with whether its `Configure` ran.

Record `Install` and `Ready` apart: SPIRE's `Ready` can pass before its `Install` has applied `kluster-workload`, so `Ready` alone does not prove an addon is whole.

Give it methods that answer whether the cluster is complete, which addons are missing, and which profiles are not configured. Reading distinguishes no marker from a failed read. Writing creates or updates.

Nothing calls it yet. No `after`: this is the first layer.

## Done when

- Tests in `state_test.go`, with client-go's fake client, cover a round trip, an absent marker, a read error, and completeness with an addon missing, an addon installed but not Ready, and a profile not configured.
- The ADR is recorded, and `flai check --strict` is clean.

## Notes
