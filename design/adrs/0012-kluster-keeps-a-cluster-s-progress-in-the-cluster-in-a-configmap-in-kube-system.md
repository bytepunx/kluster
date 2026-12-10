---
id: ADR-0012
title: "kluster keeps a cluster's progress in the cluster, in a ConfigMap in kube-system"
status: accepted
date: 2026-12-10
supersedes: []
superseded_by: []
topics: [kluster-lib]
---

# ADR-0012 kluster keeps a cluster's progress in the cluster, in a ConfigMap in kube-system

## Context

`kluster up` takes many minutes and can fail, or be killed, after it has created the cluster. Nothing recorded how far it got, so a half-made cluster looked the same as a finished one (S-0009): `kluster status` reported it as running, and `kluster up` refused to touch it.

## Decision

`cluster.Up` writes its progress into the cluster it builds, as JSON in the ConfigMap `kluster-state` in `kube-system`. It writes it right after the cluster is created, and again after each addon's `Install`, each addon's `Ready`, and each profile's `Configure`. The marker holds a schema version, the settings that shape the install, the addons in install order, and the profiles in configure order. `Install` and `Ready` are recorded apart, because an addon's `Ready` can pass on a half-finished `Install`.

`kluster status` reads the marker to say whether a cluster is complete, and `kluster up` reads it to finish an incomplete one. A cluster with no marker is reported as unknown and never resumed.

## Consequences

- The record lives and dies with the cluster, and any machine that reaches the cluster reads it.
- A killed run leaves a true record of the last step that finished.
- An addon's `Install` and a profile's `Configure` may run again on what an earlier run left, so each must be safe to repeat.
- `kluster status` now contacts each cluster's API server.
- A cluster made before the marker existed cannot be resumed.

## Alternatives considered

- A file on the host: it outlives a cluster deleted another way, and another machine or home directory does not see it.
- Working it out from each addon's `Ready`: it cannot tell which profile a cluster should have, and passes on a half-finished install. k3d also lists clusters kluster did not make, so a guess could install addons into someone else's cluster.
- Labels on the cluster's containers: k3d and kind do not let them change after the cluster is created.
