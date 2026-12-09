---
id: T-0014
type: task
nature: feature
title: Add the --postgres-preset flag and postgres-preset kluster.yaml key to kluster up
status: done
parent: S-0004
owner: alex
created: 2026-12-09T17:03:51Z
updated: 2026-12-09T17:25:14Z
transitions:
  - to: ready
    at: 2026-12-09T17:21:40Z
    by: agent-S-0004
  - to: in-progress
    at: 2026-12-09T17:21:40Z
    by: agent-S-0004
  - to: done
    at: 2026-12-09T17:25:14Z
    by: agent-S-0004
stream: S-0004
tags: [kluster, go]
touches: [kluster/cmd/up.go]
after: [T-0013]
usage:
  source: log
  seconds: 214
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 7
      output: 1079
      cache_read: 502482
      cache_write: 6854
      cost: 0.1734
---
# T-0014 Add the --postgres-preset flag and postgres-preset kluster.yaml key to kluster up

## Work

- In `kluster/cmd/up.go`, add a `--postgres-preset` string flag, empty by default, whose help lists the valid presets.
- Read it with `stringFlag(cmd, "postgres-preset", "postgres-preset")`, so a project's `kluster.yaml` can set `postgres-preset:` and the flag overrides it, and pass it as `ClusterConfig.PostgresResourcesPreset`.
- Do no validation in the CLI: `kluster-lib` validates it (ADR-0002).

Waits for T-0013, which adds the `ClusterConfig` field this sets.

## Done when

- `go build ./...` and `go vet ./...` in `kluster` pass.
- `kluster up --help` lists `--postgres-preset`.
- A `kluster.yaml` with `postgres-preset: small` and no flag yields `PostgresResourcesPreset` `small`; the flag overrides the file.

## Notes
