---
id: S-0002
type: story
nature: improvement
title: Bring both Go modules to the latest client-go
status: backlog
owner: alex
created: 2026-12-09T16:14:36Z
updated: 2026-12-09T16:14:36Z
transitions: []
tags: [kluster-lib, kluster]
topics: [go]
touches: [kluster-lib/go.mod, kluster-lib/go.sum, kluster/go.mod, kluster/go.sum, go.work.sum, design/tech/kubernetes-client.md]
agent:
  harness: claude-code
---
# S-0002 Bring both Go modules to the latest client-go

## Goal

`kluster` requires `k8s.io/client-go` v0.37.0 and `kluster-lib` requires v0.36.3. Inside the `go.work` workspace both build at v0.37.0, but `kluster-lib` built on its own, as another project importing it would build it, uses v0.36.3. Both modules should require the same, latest client-go release, with `k8s.io/api` and `k8s.io/apimachinery` to match.

## Acceptance criteria
- [ ] `kluster-lib` and `kluster` both require the latest released `k8s.io/client-go`, with `k8s.io/api` and `k8s.io/apimachinery` at the matching version.
- [ ] `cd kluster-lib && go build ./... && go test ./...` passes outside the workspace (`GOWORK=off`), as it does inside it.
- [ ] Helm v4, k3d, kind, and controller-runtime still resolve with that client-go; any one that forces another version is recorded in the story's Notes.
- [ ] `make test`, `make lint`, and `make cluster` pass.
- [ ] design/tech/kubernetes-client.md gives one version for both modules.

## Tasks

## Notes

Found during the flai import review on 2026-12-09.
