---
id: ADR-0008
title: "SPIRE is installed from SPIFFE's hardened charts, spire-crds then spire, pinned like every other chart"
status: accepted
date: 2026-12-09
supersedes: []
superseded_by: []
refines: [ADR-0005]
---

# ADR-0008 SPIRE is installed from SPIFFE's hardened charts, spire-crds then spire, pinned like every other chart

## Context

ADR-0005 installs SPIRE from the `spiffe/spire` chart at `https://spiffe.github.io/helm-charts/`. SPIFFE stopped publishing there: its newest `spire` chart is 0.13.0 (2023-09-15), which ships SPIRE 1.7.2, so `kluster charts update` could never move SPIRE forward. The maintained charts are at `https://spiffe.github.io/helm-charts-hardened/`, where the CRDs are a chart of their own, `spire-crds`. Found in S-0003.

## Decision

The `spire` addon installs two Helm releases in `spire-system` from `https://spiffe.github.io/helm-charts-hardened/`: `spire-crds`, then `spire`. `versions.Catalog` pins both, so `kluster charts update` keeps them on the latest stable release. kluster's values keep everything in the release namespace, set the trust domain and cluster name under `global.spire`, let the Controller Manager reconcile classless `ClusterSPIFFEID`s so the profile's `kluster-workload` is the only workload identity, and turn off the chart's own `ClusterSPIFFEID`s and the OIDC discovery provider. Everything else in ADR-0005 stands.

## Consequences

- SPIRE follows upstream releases: 0.31.1 (SPIRE 1.16.0) on 2026-12-09.
- A `chart-versions.yaml` written before this change pins `spire: 0.13.0` and lacks `spire-crds`; `kluster up` warns about the missing entry, and the user runs `kluster charts update` once.
- The chart's own `ClusterSPIFFEID`s are off, so a release never holds one that the Controller Manager's webhook rejects before its pod is up.

## Alternatives considered

- Stay on `spiffe/spire` 0.13.0: SPIRE three years old and never updated.
- Give `kluster-workload` the chart's `className` instead of watching classless resources: ties the profile to a chart-generated name.
