---
id: ADR-0004
title: Profiles compose addons installed in topological order
status: accepted
date: 2026-12-09
supersedes: []
superseded_by: []
---

# ADR-0004 Profiles compose addons installed in topological order

## Context

Backfilled on import from `design/draft.md`; decided when the project began, 2026-06-25.

Users want a ready cluster for a product (Signet, AuthStar), not a list of charts. Charts depend on each other: SPIRE's controller manager and Traefik TLS need cert-manager first, and Signet needs SPIRE.

## Decision

An **addon** is one installable unit implementing `Addon` (`Name`, `Requires`, `Install`, `Uninstall`, `Ready`). A **profile** implementing `Profile` names the addons it needs, the profiles it requires, and a `Configure` step that runs after every addon is ready. `cluster.Up` resolves the requested profiles and extra addons, orders all addons by topological sort over `Requires`, installs each and waits for it to be ready, then runs each profile's `Configure` in dependency order. Unknown names and cycles are refused before the cluster is created.

## Consequences

- Install order is deterministic and visible in the progress output.
- A profile's `Configure` can rely on every CRD its addons installed.
- A failure after creation leaves the cluster behind; the error says to run `kluster down` and retry.

## Alternatives considered

- One ordered list per profile: duplicates ordering across profiles and breaks when they are combined.
