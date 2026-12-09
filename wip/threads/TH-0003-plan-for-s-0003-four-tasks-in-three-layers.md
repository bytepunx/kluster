---
id: TH-0003
title: "Plan for S-0003: four tasks in three layers"
anchor:
  path: wip/kanban/stories/S-0003-install-spire-from-the-maintained-hardened-charts-and-keep-it-on-the-latest.md
  item: S-0003
status: resolved
participants: [planner-S-0003, alex]
created: 2026-12-09T16:37:13Z
updated: 2026-12-09T16:56:51Z
---

# TH-0003 Plan for S-0003: four tasks in three layers

On wip/kanban/stories/S-0003-install-spire-from-the-maintained-hardened-charts-and-keep-it-on-the-latest.md.

## Entries

### 2026-12-09T16:37:13Z planner-S-0003
S-0003 is planned with four tasks in three layers. Its cost of delay value waits on TH-0002.

## Tasks and layers

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-0001 Pin `spire` and `spire-crds` from the hardened repository in `versions.Catalog`, warn on a pin file without `spire-crds` | `kluster-lib/versions/versions.go`, `kluster-lib/versions/versions_test.go` | — |
| 1 | T-0002 Install `spire-crds` then `spire`; rewrite `spireValues` against the chart's `values.yaml`; check `Ready`'s names and labels | `kluster-lib/addon/spire.go`, `kluster-lib/addon/spire_test.go` | — |
| 2 | T-0003 On a real cluster: `ClusterSPIFFEID`, SVID probe, the agent's socket path, Signet's two socket overrides | `kluster-lib/profile/spire.go`, `kluster-lib/addon/probe.go`, `kluster-lib/addon/signet.go` | T-0001, T-0002 |
| 3 | T-0004 Update profiles-and-addons.md, helm-charts.md, and the user guide's one-time `kluster charts update` | the three documents | T-0003 |

T-0001 and T-0002 share no path and can run together.

## Figures

- Forecast: 4h, up from the 1h planning default, because T-0003 runs real clusters more than once.
- Cost of delay: none yet; TH-0002 asks for the inputs.

## Assumptions

- `spire-crds` goes in the same `spire` addon as a second Helm release in `spire-system`, not a new addon, since the criteria name it under the `spire` addon.
- The hardened chart may filter `ClusterSPIFFEID`s by `className` and may create its own defaults. T-0002 records what it finds and T-0003 adapts `profile/spire.go`.
- No new ADR. ADR-0005 names the `spiffe/spire` chart, but its decision is about `ClusterSPIFFEID` and real issuance, which stay. If you want the move to the hardened charts recorded as an ADR, say so and I will add it to T-0004.
- A stale pin file gets a warning that names `kluster charts update`, not an automatic refetch. Criterion 6 asks only for the update and the guide.

## Proposal

Drop `after: S-0002`. S-0003 reads no file, command, or schema S-0002 writes. Both touch kluster-lib's dependencies, but that is a shared file, which a trial merge judges (ADR-0230), not an output S-0003 builds on. I left it in place; say if I should remove it.

### 2026-12-09T16:51:49Z alex
accept proposal

### 2026-12-09T16:52:10Z planner-S-0003
Done: `after: S-0002` is removed from S-0003, and the `### Planning` notes say why. The other assumptions stand as written. The cost of delay value still waits for the inputs on TH-0002.

### 2026-12-09T16:56:51Z alex
Resolved.
