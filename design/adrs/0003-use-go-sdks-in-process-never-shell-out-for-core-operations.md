---
id: ADR-0003
title: "Use Go SDKs in-process, never shell out for core operations"
status: accepted
date: 2026-12-09
supersedes: []
superseded_by: []
---

# ADR-0003 Use Go SDKs in-process, never shell out for core operations

## Context

Backfilled on import from `design/draft.md`; decided when the project began, 2026-06-25.

Shelling out to `k3d`, `kind`, `helm`, or `kubectl` makes kluster depend on binaries a user must install at matching versions, and turns errors into parsed text.

## Decision

kluster is written in Go and calls its dependencies as libraries: k3d and kind for cluster lifecycle, the Helm v4 SDK through `go-helm-client` for chart installs, and `client-go` for Kubernetes resources, including server-side apply of static manifests. `kluster setup`, which checks for and installs host prerequisites such as `kubectl`, is the one command that runs other programs.

## Consequences

- Docker is the only runtime prerequisite.
- Typed errors and in-process readiness waits replace parsing command output.
- kluster tracks these libraries' Go APIs, so an upgrade of k3d, kind, Helm, or client-go can be a code change.

## Alternatives considered

- TypeScript: no k3d, kind, or Helm library, so lifecycle and installs would need subprocesses anyway.
- Shelling out from Go: fewer dependencies in `go.mod`, at the cost of the binary prerequisites above.
