---
id: ADR-0002
title: "kluster-lib holds all automation, the CLI is a thin shell"
status: accepted
date: 2026-12-09
supersedes: []
superseded_by: []
---

# ADR-0002 kluster-lib holds all automation, the CLI is a thin shell

## Context

Backfilled on import from `design/draft.md`; decided when the project began, 2026-06-25.

Cluster automation is useful beyond the CLI: in tests, in other tools, and in CI harnesses. Logic that lives in Cobra commands cannot be imported or unit tested on its own.

## Decision

The repository is two Go modules in one workspace. `kluster-lib` contains all cluster lifecycle, addon, profile, and chart-version logic and has no CLI dependency. `kluster` is a Cobra CLI that parses flags and `kluster.yaml`, builds a `ClusterConfig`, calls `kluster-lib`, and renders output. It contains no automation logic.

## Consequences

- `kluster-lib` is importable and testable without the CLI.
- Every new behaviour lands in `kluster-lib` first; a change to the CLI alone is a change to flags or output.
- Cobra and Viper are dependencies of `kluster` only.

## Alternatives considered

- One module: simpler to build, but nothing stops automation creeping into commands.
