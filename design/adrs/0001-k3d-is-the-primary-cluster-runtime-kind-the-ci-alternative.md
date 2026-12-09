---
id: ADR-0001
title: "k3d is the primary cluster runtime, kind the CI alternative"
status: accepted
date: 2026-12-09
supersedes: []
superseded_by: []
---

# ADR-0001 k3d is the primary cluster runtime, kind the CI alternative

## Context

Backfilled on import from `design/draft.md`; decided when the project began, 2026-06-25, with kind added later as a second provider.

kluster needs a Kubernetes runtime that starts in seconds on a developer machine, runs several named clusters side by side, and works the same way in CI. The SPIFFE/SPIRE stack must attest workloads in it without shims.

## Decision

k3d (k3s in Docker) is the default runtime, behind the `Provider` interface in `kluster-lib/provider/`, called through the `github.com/k3d-io/k3d/v5` Go library. kind is a second `Provider`, called through `sigs.k8s.io/kind`, selected with `--provider kind`, for CI pipelines that want upstream Kubernetes.

## Consequences

- No VM layer on any platform; Docker is the only prerequisite.
- k3s ships Flannel, CoreDNS, metrics-server, local-path-provisioner, and Traefik, so the core layer needs no install step and `traefik-tls` configures the bundled Traefik in place.
- Every command for one cluster must use the same `--provider`.
- kind raises the host's inotify limits on create, because its nodes share the host kernel; `kluster down` does not revert them.

## Alternatives considered

- Bare k3s: needs a VM on macOS and Windows and no simple multi-cluster story.
- kind as the only runtime: its Docker-in-Docker topology had known SPIRE attestation surface issues at the time, and it produces no k3s bundled extras.
