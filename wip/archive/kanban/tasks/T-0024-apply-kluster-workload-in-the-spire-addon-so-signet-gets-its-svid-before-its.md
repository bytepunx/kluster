---
id: T-0024
type: task
nature: remediation
title: Apply kluster-workload in the spire addon so Signet gets its SVID before its Ready
status: done
parent: S-0003
owner: alex
created: 2026-12-09T17:51:58Z
updated: 2026-12-09T17:58:37Z
transitions:
  - to: ready
    at: 2026-12-09T17:52:00Z
    by: agent-S-0003
  - to: in-progress
    at: 2026-12-09T17:52:00Z
    by: agent-S-0003
  - to: done
    at: 2026-12-09T17:58:37Z
    by: agent-S-0003
stream: S-0003
tags: [kluster-lib]
touches: [kluster-lib/addon/spire.go, kluster-lib/profile/spire.go, scripts/cluster.sh, design/system/profiles-and-addons.md, Makefile, docs/contributors/index.md, kluster-lib/addon/spire_test.go]
after: [T-0003]
usage:
  source: log
  seconds: 397
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 30
      output: 7562
      cache_read: 2184519
      cache_write: 49437
      cost: 0.914
---
# T-0024 Apply kluster-workload in the spire addon so Signet gets its SVID before its Ready

## Work

On a real `kluster up --profile signet` (TH-0011), signetd unsealed, then restarted every 45 seconds with `dial SPIRE at unix:///run/spire/sockets/spire-agent.sock: context canceled`, and the cluster held no `ClusterSPIFFEID`. kluster installs every addon and waits for its `Ready` before any profile's `Configure`, and the spire profile's `Configure` is what applies `kluster-workload`. The old chart's default `ClusterSPIFFEID` used to cover that gap; T-0002 turned it off.

- `kluster-lib/addon/spire.go`: apply `kluster-workload` in `Install`, after the `spire` release is installed, so every addon after `spire` gets SVIDs. Retry the apply for a bounded time while the Controller Manager's webhook has no endpoints.
- `kluster-lib/profile/spire.go`: `Configure` keeps the SVID probe only.
- `scripts/cluster.sh`: bring up the `signet` profile, which includes `spire` and its probe, so the cluster tier catches this.
- `design/system/profiles-and-addons.md`: say where `kluster-workload` is applied.

Waits for T-0003, whose cluster run found it.

## Done when

- The cluster tier brings up `--profile signet`, with the SVID probe passing and signetd unsealed and Ready.
- `flai test` passes on the changed paths.

## Notes

`flai test` on the changed paths passed all three tiers: markdown, test, and the cluster tier, now `kluster up --profile signet`, in 5m33s. That run's exit 0 means the signet addon's `Ready` saw the Deployment ready and signetd's `unsealed via Kubernetes Secret` line, and the spire profile's SVID probe passed.
