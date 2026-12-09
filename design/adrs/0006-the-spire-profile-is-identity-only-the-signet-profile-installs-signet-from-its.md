---
id: ADR-0006
title: "The spire profile is identity only, the signet profile installs Signet from its OCI chart"
status: accepted
date: 2026-12-09
supersedes: []
superseded_by: []
---

# ADR-0006 The spire profile is identity only, the signet profile installs Signet from its OCI chart

## Context

The first profile, named `signet`, installed SPIRE, cert-manager, and Traefik TLS but not Signet. The name conflated the identity layer with the product built on it. It was renamed `spire` on 2026-07-02, and a real `signet` profile was added on 2026-07-04. Backfilled on import from `design/draft.md`.

## Decision

The `spire` profile installs the SPIFFE/SPIRE identity layer only. The `signet` profile requires `spire` and installs Signet from its own published chart, `oci://ghcr.io/bytepunx/charts/signet`, for a fully unattended dev install: kluster creates the auto-unseal master key Secret before the chart installs, generates the audit-chain key, enables the chart's in-cluster CockroachDB, and overrides the chart's SPIRE socket path and filename to match the `spiffe/spire` chart. Its `Ready` waits for Signet's unseal confirmation in the pod log.

## Consequences

- `kluster up --profile signet` gives a usable, unsealed Signet with no `signet init` step.
- The master key is never regenerated once its Secret exists.
- Signet's chart is not pinned by `chart-versions.yaml`, since OCI registries serve no `index.yaml`; it resolves to the latest published chart.
- These conveniences are for development only.

## Alternatives considered

- Hand-rolled Signet manifests: drift from Signet's own chart.
- Keeping the `signet` name for the identity profile: kept the confusion it caused.
