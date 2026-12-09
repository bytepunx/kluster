---
id: T-0002
type: task
nature: remediation
title: Install spire-crds then spire from the hardened charts with values checked against the chart
status: backlog
parent: S-0003
owner: alex
created: 2026-12-09T16:35:55Z
updated: 2026-12-09T16:35:55Z
transitions: []
stream: S-0003
tags: [kluster-lib]
touches: [kluster-lib/addon/spire.go, kluster-lib/addon/spire_test.go]
---
# T-0002 Install spire-crds then spire from the hardened charts with values checked against the chart

## Work

In `kluster-lib/addon/spire.go`, change the repository to `https://spiffe.github.io/helm-charts-hardened/` and install two Helm releases in `spire-system`: `spire-crds` first, at `versions.For("spire-crds")`, then `spire`, at `versions.For("spire")`. `Uninstall` removes `spire`, then `spire-crds`.

Rewrite `spireValues` for the hardened chart's schema, reading the chart's own `values.yaml` at the pinned version: `global.spire.trustDomain`, `global.spire.clusterName`, the Controller Manager, and the SPIFFE CSI driver. Keep the install and delete hooks off if the chart still has them. Check whether the chart creates default `ClusterSPIFFEID`s and a `className` the Controller Manager filters on; record what you find in this task's Notes, since the next task applies kluster's own `ClusterSPIFFEID` against it.

Check that `Ready` still finds `spire-server` (StatefulSet), `spire-agent` (DaemonSet), and the agent pods by the labels it selects; the hardened chart may name or label them differently.

Add `kluster-lib/addon/spire_test.go`: `spireValues` parses as YAML and carries the trust domain at each key the chart reads.

Waits for nothing: it is in the first layer with the catalog task. It calls `versions.For` by name, which needs no change in the catalog to compile.

## Done when

- `Install` installs `spire-crds`, then `spire`, from the hardened repository; `Uninstall` removes both.
- Each key in `spireValues` is one the chart's `values.yaml` at the pinned version defines, and the Notes name that version.
- `Ready`'s resource names and label selectors match the hardened chart.
- `kluster-lib/addon/spire_test.go` passes, and `flai test` passes on `kluster-lib/addon/`.

## Notes
