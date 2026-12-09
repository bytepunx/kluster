---
id: S-0002
type: story
nature: improvement
title: Bring both Go modules to the latest client-go
status: done
owner: alex
created: 2026-12-09T16:14:36Z
updated: 2026-12-09T17:16:09Z
transitions:
  - to: ready
    at: 2026-12-09T16:57:07Z
    by: alex
  - to: in-progress
    at: 2026-12-09T16:57:11Z
    by: agent-S-0002
  - to: review
    at: 2026-12-09T17:10:08Z
    by: agent-S-0002
  - to: done
    at: 2026-12-09T17:16:09Z
    by: alex
tags: [kluster-lib, kluster]
topics: [go]
touches: [kluster-lib/go.mod, kluster-lib/go.sum, kluster/go.mod, kluster/go.sum, go.work.sum, design/tech/kubernetes-client.md, design/tech/docker.md, design/tech/support-libraries.md, design/issues/I-0003-the-manifest-declares-no-lint-tier-so-flai-test-and-the-close-out-never-run.md, design/issues/summary.md, design/issues/I-0002-flai-check-finds-item-parent-list-outside-the-story-at-close-out.md]
agent:
  harness: claude-code
usage:
  source: log
  seconds: 785
  priced_by: harness
  turns:
    - day: 2026-12-09
      ceremony: 1
      test_runs: 3
      hand_edits: 3
      work: 36
  models:
    - model: claude-opus-5-5
      input: 90
      output: 13019
      cache_read: 4883844
      cache_write: 122068
      cost: 2.2141
  strategic:
    - kind: orchestrator
      seconds: 23
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 30
          output: 253
          cache_read: 866897
          cache_write: 112568
          cost: 0.9556
---
# S-0002 Bring both Go modules to the latest client-go

## Goal

`kluster` requires `k8s.io/client-go` v0.37.0 and `kluster-lib` requires v0.36.3. Inside the `go.work` workspace both build at v0.37.0, but `kluster-lib` built on its own, as another project importing it would build it, uses v0.36.3. Both modules should require the same, latest client-go release, with `k8s.io/api` and `k8s.io/apimachinery` to match.

## Acceptance criteria
- [x] `kluster-lib` and `kluster` both require the latest released `k8s.io/client-go`, with `k8s.io/api` and `k8s.io/apimachinery` at the matching version.
- [x] `cd kluster-lib && go build ./... && go test ./...` passes outside the workspace (`GOWORK=off`), as it does inside it.
- [x] Helm v4, k3d, kind, and controller-runtime still resolve with that client-go; any one that forces another version is recorded in the story's Notes.
- [x] `make test`, `make lint`, and `make cluster` pass.
- [x] design/tech/kubernetes-client.md gives one version for both modules.

## Tasks
- T-0005 Require client-go, api, and apimachinery v0.37.4 in both Go modules
- T-0006 Record one client-go version for both modules in the tech docs

## Notes

Found during the flai import review on 2026-12-09.

Resolution at v0.37.4 (latest stable client-go on 2026-12-09), checked with `GOWORK=off go list -m` in `kluster-lib`: Helm v4.2.4, k3d v5.9.0, kind v0.32.0, and controller-runtime v0.24.1 all resolve unchanged. None forces another client-go version.

`kluster` did not build on its own (`GOWORK=off`), on main as well: `replace` directives in `kluster-lib/go.mod` (`github.com/moby/go-archive` v0.1.0, `github.com/docker/cli` v28.5.2) do not apply to a module that depends on it. `kluster/go.mod` now carries the same two replaces. Any other project importing `kluster-lib` needs them too.
