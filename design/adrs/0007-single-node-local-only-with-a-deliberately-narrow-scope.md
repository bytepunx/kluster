---
id: ADR-0007
title: "Single-node, local-only, with a deliberately narrow scope"
status: accepted
date: 2026-12-09
supersedes: []
superseded_by: []
---

# ADR-0007 Single-node, local-only, with a deliberately narrow scope

## Context

Backfilled on import from `design/draft.md`; decided when the project began, 2026-06-25.

kluster exists to make Signet and AuthStar testable on one machine. Every extra component costs start time, memory, and maintenance.

## Decision

Clusters are single-node and local-only. kluster does not include policy enforcement (OPA/Gatekeeper, Kyverno), a service mesh (Linkerd, Istio), MetalLB or load-balancer emulation, a standalone OpenBao addon, or production deployment tooling. SPIFFE/SPIRE with cert-manager covers mTLS, and k3s's bundled Traefik terminates TLS.

## Consequences

- Clusters stay fast to create and cheap to throw away.
- Behaviour across several nodes, such as DaemonSet scheduling, is not tested here.
- Any of these can be added by a later ADR when a concrete need appears.

## Alternatives considered

- Multi-node by default: slower and heavier for no current test need.
