---
id: T-0047
type: task
nature: feature
title: kluster up reads the dex block of kluster.yaml into ClusterConfig
status: done
parent: S-0012
owner: alex
created: 2026-12-13T10:41:14Z
updated: 2026-12-13T11:10:09Z
transitions:
  - to: ready
    at: 2026-12-13T11:08:14Z
    by: agent-S-0012
  - to: in-progress
    at: 2026-12-13T11:08:14Z
    by: agent-S-0012
  - to: done
    at: 2026-12-13T11:10:09Z
    by: agent-S-0012
stream: S-0012
tags: [kluster, cli, dex]
touches: [kluster/cmd/up.go, kluster/cmd/config.go, kluster/cmd/config_test.go]
after: [T-0044]
usage:
  source: log
  seconds: 115
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 11
      output: 3117
      cache_read: 666228
      cache_write: 13236
      cost: 0.293
---
# T-0047 kluster up reads the dex block of kluster.yaml into ClusterConfig

## Work

Waits for T-0044, whose Dex block in `provider.ClusterConfig` it fills.

- Read a `dex:` block from `kluster.yaml` in `kluster/cmd/config.go` with Viper, keys in kebab-case like `postgres-preset`: `redirect-uris`, a list of URLs, and `static-users`, a list of `email`, `hash` or `password`, `username`, and `user-id`.
- Set it on the `ClusterConfig` that `runUp` in `kluster/cmd/up.go` builds. No flag: the settings live in the file, which is what keeps them across runs. The CLI only parses and passes them on; validation stays in kluster-lib (ADR-0002).
- Add `kluster/cmd/config_test.go`: a file with the block, a file without it, and a block with an unknown key, which is reported rather than dropped silently.

## Done when

- `go test ./...` in `kluster` passes, with the new tests in `kluster/cmd/config_test.go`.
- `kluster up` with a `kluster.yaml` holding the block passes its settings to `cluster.Up`.

## Notes
