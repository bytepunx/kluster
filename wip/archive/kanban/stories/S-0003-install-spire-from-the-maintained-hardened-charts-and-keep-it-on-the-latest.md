---
id: S-0003
type: story
nature: remediation
title: Install SPIRE from the maintained hardened charts and keep it on the latest release
status: done
owner: alex
created: 2026-12-09T16:17:35Z
updated: 2026-12-09T18:14:10Z
transitions:
  - to: ready
    at: 2026-12-09T16:56:58Z
    by: alex
  - to: in-progress
    at: 2026-12-09T17:16:14Z
    by: agent-S-0003
  - to: review
    at: 2026-12-09T18:04:15Z
    by: agent-S-0003
  - to: done
    at: 2026-12-09T18:14:10Z
    by: alex
blocked:
  - from: 2026-12-09T17:37:23Z
    until: 2026-12-09T17:44:49Z
    reason: awaiting the operator on TH-0011
tags: [kluster-lib]
topics: [spire, signet]
touches: [kluster-lib/addon/spire.go, kluster-lib/versions/versions.go, kluster-lib/addon/signet.go, kluster-lib/profile/spire.go, design/system/profiles-and-addons.md, design/tech/helm-charts.md, docs/users/index.md, kluster-lib/versions/versions_test.go, kluster-lib/addon/spire_test.go, design/issues/I-0002-flai-check-finds-item-parent-list-outside-the-story-at-close-out.md, design/issues/summary.md, scripts/cluster.sh, design/adrs/0008-spire-is-installed-from-spiffe-s-hardened-charts-spire-crds-then-spire-pinned.md, design/adrs/README.md, Makefile, docs/contributors/index.md]
after: [S-0002]
agent:
  harness: claude-code
usage:
  source: log
  seconds: 2428
  priced_by: harness
  turns:
    - day: 2026-12-09
      ceremony: 1
      hand_edits: 4
      work: 79
  models:
    - model: claude-opus-5-5
      input: 278
      output: 67390
      cache_read: 19186660
      cache_write: 464111
      cost: 8.2998
  strategic:
    - kind: planner
      seconds: 1170
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 120
          output: 25910
          cache_read: 6448477
          cache_write: 133194
          cost: 2.8739
    - kind: orchestrator
      seconds: 50
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 64
          output: 590
          cache_read: 1761765
          cache_write: 218597
          cost: 1.9137
cost_of_delay:
  inputs:
    revenue_per_week: 0
    penalty_per_week: 0
    time_lost_per_cycle: 1h
    by: alex
    at: 2026-12-09T16:56:25Z
---
# S-0003 Install SPIRE from the maintained hardened charts and keep it on the latest release

## Goal

kluster installs SPIRE from `https://spiffe.github.io/helm-charts/`, a repository SPIFFE stopped publishing to. Its newest `spire` chart is 0.13.0 (2023-09-15), which ships SPIRE 1.7.2, so every cluster runs a SPIRE more than three years old, and `kluster charts update` can never move it forward. The maintained charts are in `https://spiffe.github.io/helm-charts-hardened/`: `spire` 0.31.1 (SPIRE 1.16.0, 2026-11-27) and a separate `spire-crds` chart (0.6.1), which must be installed before `spire`. Move the `spire` addon to the hardened charts so `kluster charts update` keeps it on the latest release, the way the other addons are kept current.

## Acceptance criteria
- [x] The `spire` addon installs `spire-crds`, then `spire`, from `https://spiffe.github.io/helm-charts-hardened/`, and `versions.Catalog` pins both, so `kluster charts list` shows them and `kluster charts update` moves them to the latest release.
- [x] A fresh `kluster charts update` resolves `spire` to the hardened repository's latest chart (0.31.1 or later as of 2026-12-09), not 0.13.0.
- [x] `spireValues` is rewritten for the hardened chart's values schema: trust domain, cluster name, Controller Manager, and the SPIFFE CSI driver, with each key checked against the chart's own `values.yaml` at the pinned version.
- [x] The `spire` profile's `ClusterSPIFFEID` applies and its SVID probe passes, so `kluster up --profile spire` and `make cluster` pass.
- [x] The agent's Workload API socket path is confirmed on a real cluster, and the `signet` addon's `spire.socketHostPath` and `signet.spireSocket` overrides match it; `kluster up --profile signet` comes up unsealed.
- [x] A user whose `~/.config/kluster/chart-versions.yaml` still pins `spire: 0.13.0` from the old repository gets the hardened chart after `kluster charts update`; the user guide says to run it once.
- [x] design/system/profiles-and-addons.md, design/tech/helm-charts.md, and docs/users/index.md name the hardened repository and the two charts.

## Tasks
- T-0001 Pin spire and spire-crds from the hardened chart repository in the version catalog
- T-0002 Install spire-crds then spire from the hardened charts with values checked against the chart
- T-0003 Prove SVID issuance and Signet's socket wiring on a real cluster with the hardened SPIRE
- T-0004 Document the hardened SPIRE charts and the one-time charts update
- T-0024 Apply kluster-workload in the spire addon so Signet gets its SVID before its Ready

## Notes

Found during the flai import review on 2026-12-09: the integration tier pinned `spire` 0.13.0 while the README's example output showed 0.23.1. The `spire` addon's repository is `spireRepoURL` in kluster-lib/addon/spire.go, and the Catalog entry is in kluster-lib/versions/versions.go. Ordered after S-0002 (client-go), since both change kluster-lib's dependencies and the cluster test; drop the `after` if S-0002 should not hold it.
