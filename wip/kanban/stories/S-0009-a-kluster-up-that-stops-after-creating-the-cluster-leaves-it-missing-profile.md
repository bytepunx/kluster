---
id: S-0009
type: story
nature: remediation
title: A kluster up that stops after creating the cluster leaves it missing profile addons, which kluster status reports as running and kluster up cannot finish
status: backlog
owner: alex
created: 2026-12-10T06:31:10Z
updated: 2026-12-10T06:31:10Z
transitions: []
tags: [kluster-lib]
touches: [kluster-lib/cluster/cluster.go, kluster/cmd/status.go, kluster/cmd/up.go, docs/users/index.md, CHANGELOG.md]
agent:
  harness: claude-code
draft: true
---
# S-0009 A kluster up that stops after creating the cluster leaves it missing profile addons, which kluster status reports as running and kluster up cannot finish

## Goal

`kluster up --profile authstar` can end with a cluster that is missing some of its profile's addons, and nothing afterwards shows it. On 2026-12-09 authstar's `authstar-integration` cluster was created at 13:28 MST. Its addons up to Postgres went in (Postgres was Ready at 13:36:42). ClickHouse, the profile's last addon, never did: there was no `clickhouse` namespace, Helm release, or pulled image. The profile's `Configure` step presumably never ran either. The run's own output was not kept, so it is unknown whether `Up` returned an error or the process was stopped. Either way the result was the same:

- `kluster status` (and `flai kluster status`) reported the cluster as `running` like any complete one.
- Running `kluster up` again is refused because the cluster exists, so the only way to finish it is `kluster down` and a full rebuild.
- Downstream tools went ahead regardless. authstar's `flai serve` promoted main into the cluster, and the chart's `db-init` Job failed deep in a Helm hook with `curl: (6) Could not resolve host: clickhouse.clickhouse.svc.cluster.local`.

`cluster.Up` records nothing about how far it got. A failed or stopped run therefore leaves a half-made cluster that looks the same as a finished one.

Make a half-made cluster visible, and make it possible to finish it without destroying it.

## Acceptance criteria
- [ ] `kluster status` reports each cluster as complete or incomplete. For an incomplete one it names the profile addons that are not installed and Ready, and whether the profiles' `Configure` ran. This holds whether `Up` failed on an addon or the process was killed partway.
- [ ] `kluster up` against an existing kluster-managed cluster that is incomplete installs the missing addons in dependency order, waits for each to be Ready, and runs the profiles' `Configure`. It does not refuse because the cluster exists, and it does not touch addons that are already Ready. A complete cluster still makes `kluster up` refuse as today.
- [ ] The guidance printed when `Up` fails after the cluster is created names the resume path as well as `kluster down`.
- [ ] Tests in `kluster-lib/cluster` that need no real cluster cover both paths: an `Up` that stops after one addon leaves an incomplete cluster with that addon named missing, and a resumed `Up` completes it.
- [ ] docs/users/index.md and the changelog's Unreleased section describe the incomplete state and how to finish it.

## Tasks

## Notes

Reported from authstar on 2026-12-10 while diagnosing its failed promotion of main (authstar TH-0217): `.flai-cache/kluster/logs/authstar/deploy.log` in authstar. Related: S-0008, the spire pin failure that left the same cluster half-made earlier the same day. That one fails before creating the cluster once fixed. This story covers any addon failure or interruption after the cluster is created.

A way to record progress, for the planner to weigh: write a marker into the cluster (for example a ConfigMap in `kube-system` holding the profile, addon list, and those done) as each addon becomes Ready and after `Configure`. `status` and a resumed `up` would read it, falling back to each addon's `Ready` check for clusters made before the marker existed.
