---
id: S-0010
type: story
nature: improvement
title: flai test on a Go path starts the cluster tier's real k3d cluster
status: done
owner: alex
created: 2026-12-10T21:38:08Z
updated: 2026-12-10T23:06:47Z
transitions:
  - to: ready
    at: 2026-12-10T23:03:11Z
    by: alex
  - to: in-progress
    at: 2026-12-10T23:03:15Z
    by: agent-S-0010
  - to: review
    at: 2026-12-10T23:06:06Z
    by: agent-S-0010
  - to: done
    at: 2026-12-10T23:06:47Z
    by: alex
tags: []
topics: [testing, tooling]
touches: [system-flow.yaml, docs/contributors/index.md, design/issues/I-0004-flai-test-on-a-go-path-starts-the-cluster-tier-s-real-k3d-cluster.md, design/issues/summary.md]
agent:
  harness: claude-code
usage:
  source: log
  seconds: 175
  priced_by: harness
  turns:
    - day: 2026-12-10
      work: 17
  models:
    - model: claude-opus-5-5
      input: 38
      output: 4713
      cache_read: 1782219
      cache_write: 106010
      cost: 1.2989
  strategic:
    - kind: planner
      seconds: 4295
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 52
          output: 6010
          cache_read: 3593897
          cache_write: 70326
          cost: 1.4018
    - kind: orchestrator
      seconds: 11
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 8
          output: 54
          cache_read: 167063
          cache_write: 80866
          cost: 0.2756
cost_of_delay:
  inputs:
    time_lost_per_cycle: 3m
    by: flai
    at: 2026-12-10T21:38:08Z
forecast:
  duration: 10m
  delivery: 2026-12-10T23:19:00Z
  basis: "Its own forecast of 10m; 1st in the pull order with an in-progress limit of 2, with nothing ahead of it."
  by: flai
  at: 2026-12-10T23:03:02Z
finalized:
  by: alex
  at: 2026-12-10T21:48:18Z
---
# S-0010 flai test on a Go path starts the cluster tier's real k3d cluster

## Goal

This story remediates [I-0004](../../../design/issues/I-0004-flai-test-on-a-go-path-starts-the-cluster-tier-s-real-k3d-cluster.md), "flai test on a Go path starts the cluster tier's real k3d cluster". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0004 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0004 is closed with `flai issue close I-0004 --reason` saying what fixed it

## Tasks
- T-0039 Mark the cluster tier all_only, so flai test on a Go path leaves it out
- T-0041 Close I-0004 naming the all_only cluster tier that fixed it

## Notes

Cost of delay inputs set by flai from I-0004. time_lost_per_cycle 3m: 3m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-10T20:52:21Z, 0 days before this story; under one cycle counts as one).

### Planning

Proposed fix, from I-0004's one instance: add `all_only: true` to the `cluster` tier in `system-flow.yaml` and keep its `paths`. `flai test` on paths never runs an `all_only` tier. `flai verify` still selects one by its `paths`, and both the job on entering review and the acceptance run through it, so each keeps the cluster test for a story that changes Go code. `manual` was rejected: `flai verify` never selects a manual tier.

Touches. The story declared none, so `flai touches suggest` started from the fix's own files. Its co-change list added nothing this story changes.

- `system-flow.yaml`: layout. The tier's declaration.
- `docs/contributors/index.md`: layout. Its test tiers table says when `cluster` runs.
- `design/issues/I-0004-…md`: declared by criterion 2. `flai issue close` writes it.
- `design/issues/summary.md`: layout. flai writes it again when an issue closes.

Forecast: 10m. `flai forecast` gives 5m, from 5 done improvement stories. It is raised because S-0006, the same kind of manifest change, took its agent 11m with its close-out.

Cost of delay: no value yet. `flai cod` needs `planning.hour_rate`, which is unset and the operator's. The input stands as flai set it.

No `after`: this story reads no output of another open story.
