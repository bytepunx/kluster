---
id: ADR-0005
title: SPIRE registration through ClusterSPIFFEID with real SVID issuance
status: accepted
date: 2026-12-09
supersedes: []
superseded_by: []
---

# ADR-0005 SPIRE registration through ClusterSPIFFEID with real SVID issuance

## Context

Backfilled on import from `design/draft.md`; decided when the project began, 2026-06-25.

Signet authorises callers by their SPIFFE ID. Testing it locally is only meaningful if workloads receive real SVIDs the way they do in production.

## Decision

The `spire` addon installs SPIRE from the `spiffe/spire` chart: server, agent, SPIRE Controller Manager, and the SPIFFE CSI driver. Workloads attest with Kubernetes Service Account Tokens. Registration is declarative through `ClusterSPIFFEID` resources the `spire` profile creates, never `spire-server entry create`. The `spire` profile proves issuance by running a probe pod that fetches an X.509 SVID through the CSI-mounted Workload API socket and checks its SPIFFE ID is in the trust domain.

## Consequences

- SVIDs follow workload lifecycle events, as in production.
- `kluster up --profile spire` fails if SVIDs cannot actually be issued; there is no mocked success.
- For convenience in development, the default `ClusterSPIFFEID` issues identities to workloads in every namespace but kluster's own infrastructure namespaces, which no production trust domain would do.

## Alternatives considered

- Manual registration entries: drift from production and do not follow workload changes.
- Mocked SVIDs: insufficient for Signet testing.
