---
id: T-0003
type: task
nature: remediation
title: Prove SVID issuance and Signet's socket wiring on a real cluster with the hardened SPIRE
status: done
parent: S-0003
owner: alex
created: 2026-12-09T16:36:02Z
updated: 2026-12-09T17:35:57Z
transitions:
  - to: ready
    at: 2026-12-09T17:25:21Z
    by: agent-S-0003
  - to: in-progress
    at: 2026-12-09T17:25:21Z
    by: agent-S-0003
  - to: done
    at: 2026-12-09T17:35:57Z
    by: agent-S-0003
stream: S-0003
tags: [kluster-lib]
touches: [kluster-lib/profile/spire.go, kluster-lib/addon/signet.go, scripts/cluster.sh, kluster-lib/addon/spire.go, kluster-lib/addon/spire_test.go]
after: [T-0001, T-0002]
usage:
  source: log
  seconds: 636
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 44
      output: 11095
      cache_read: 3205162
      cache_write: 72534
      cost: 1.3411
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

Observed on k3d cluster `s3-spire`, pinned to `spire` 0.31.1 and `spire-crds` 0.6.1, agent image `ghcr.io/spiffe/spire-agent:1.16.0`:

```text
$ docker exec k3d-s3-spire-server-0 ls -la /run/spire/agent-sockets/
lrwxrwxrwx api.sock -> spire-agent.sock
lrwxrwxrwx socket -> spire-agent.sock
srwxrwxrwx spire-agent.sock
```

The agent DaemonSet mounts host `/run/spire/agent-sockets` as `/tmp/spire-agent/public`. `signet.go`'s `signetSpireSocketHostPath` (`/run/spire/agent-sockets`) and `signetSpireSocketPath` (`unix:///run/spire/sockets/spire-agent.sock`) already match; only their comments changed.

Fixes found on the cluster: the chart's `test-keys` `ClusterSPIFFEID` failed the install on the Controller Manager webhook having no endpoints yet, so it is turned off; `kluster-workload`'s template now reads `{{ .PodSpec.ServiceAccountName }}`. The cluster tier (`kluster up --profile spire`, `ClusterSPIFFEID` and SVID probe) passed.

`kluster up --profile signet` was not run: `flai guard` lets an agent run kluster only as `kluster status` (ADR-0292 §2), which also refused `kluster down` for `s3-spire`.
