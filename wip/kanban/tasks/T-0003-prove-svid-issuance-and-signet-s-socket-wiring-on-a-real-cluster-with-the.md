---
id: T-0003
type: task
nature: remediation
title: Prove SVID issuance and Signet's socket wiring on a real cluster with the hardened SPIRE
status: backlog
parent: S-0003
owner: alex
created: 2026-12-09T16:36:02Z
updated: 2026-12-09T16:36:02Z
transitions: []
stream: S-0003
tags: [kluster-lib]
touches: [kluster-lib/profile/spire.go, kluster-lib/addon/probe.go, kluster-lib/addon/signet.go]
after: [T-0001, T-0002]
---
# T-0003 Prove SVID issuance and Signet's socket wiring on a real cluster with the hardened SPIRE

## Work

Run `make cluster`, then `kluster up --profile signet`, on a real k3d cluster with the hardened charts that T-0001 pins and T-0002 installs.

- `kluster-lib/profile/spire.go`: make the `kluster-workload` `ClusterSPIFFEID` apply and match what the hardened Controller Manager reconciles, such as a `className` it filters on, and make sure it does not collide with a default `ClusterSPIFFEID` the chart creates, using what T-0002 recorded.
- `kluster-lib/addon/probe.go`: keep the SVID probe passing; check the agent image lookup and the socket path it mounts.
- `kluster-lib/addon/signet.go`: confirm the agent's Workload API socket directory and file name on the node, and make `signetSpireSocketHostPath` and `signetSpireSocketPath`, behind the chart's `spire.socketHostPath` and `signet.spireSocket`, match them. Fix the comments that name the `spiffe/spire` chart.

Record in this task's Notes the socket path you observed and the commands that showed it.

Waits for T-0001 and T-0002: it runs the cluster on the versions T-0001 pins and the install T-0002 writes.

## Done when

- `make cluster` passes: `kluster up --profile spire` applies the `ClusterSPIFFEID` and the SVID probe passes.
- `kluster up --profile signet` comes up with signetd unsealed.
- The Notes record the observed socket path, and `signet.go`'s two constants match it.
- `flai test` passes on the changed paths.

## Notes
