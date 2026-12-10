---
id: S-0006
type: story
nature: improvement
title: The manifest declares no lint tier, so flai test and the close-out never run make lint
status: done
owner: alex
created: 2026-12-09T17:16:09Z
updated: 2026-12-10T21:38:08Z
transitions:
  - to: ready
    at: 2026-12-10T20:46:24Z
    by: alex
  - to: in-progress
    at: 2026-12-10T20:48:16Z
    by: agent-S-0006
  - to: review
    at: 2026-12-10T20:58:58Z
    by: agent-S-0006
  - to: done
    at: 2026-12-10T21:38:08Z
    by: alex
tags: []
topics: [testing, tooling]
touches: [scripts/lint.sh, Makefile, scripts/README.md, system-flow.yaml, docs/contributors/index.md, design/tech/golangci-lint.md, design/tech/README.md, design/issues/I-0003-the-manifest-declares-no-lint-tier-so-flai-test-and-the-close-out-never-run.md, design/issues/summary.md, design/issues/I-0004-flai-test-on-a-go-path-starts-the-cluster-tier-s-real-k3d-cluster.md, design/issues/I-0005-flai-manifest-set-tests-drops-the-comments-in-the-tests-block.md]
agent:
  harness: claude-code
usage:
  source: log
  seconds: 647
  priced_by: harness
  turns:
    - day: 2026-12-10
      test_runs: 6
      work: 23
  models:
    - model: claude-opus-5-5
      input: 66
      output: 12037
      cache_read: 3859129
      cache_write: 143520
      cost: 2.161
  strategic:
    - kind: planner
      seconds: 492
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 136
          output: 12439
          cache_read: 5506996
          cache_write: 119220
          cost: 2.7239
    - kind: orchestrator
      seconds: 22
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 24
          output: 219
          cache_read: 692317
          cache_write: 141433
          cost: 0.8201
cost_of_delay:
  inputs:
    time_lost_per_cycle: 5m
    by: flai
    at: 2026-12-09T17:16:09Z
forecast:
  duration: 1h
  delivery: 2026-12-10T22:03:00Z
  basis: "Its own forecast of 1h; 2nd in the pull order with an in-progress limit of 2, behind S-0005."
  by: flai
  at: 2026-12-10T20:35:37Z
finalized:
  by: alex
  at: 2026-12-10T20:46:18Z
---
# S-0006 The manifest declares no lint tier, so flai test and the close-out never run make lint

## Goal

This story remediates [I-0003](../../../design/issues/I-0003-the-manifest-declares-no-lint-tier-so-flai-test-and-the-close-out-never-run.md), "The manifest declares no lint tier, so flai test and the close-out never run make lint". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0003 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0003 is closed with `flai issue close I-0003 --reason` saying what fixed it

## Tasks
- T-0016 Add scripts/lint.sh running golangci-lint and point make lint at it
- T-0017 Declare a lint tier in system-flow.yaml's tests and prove flai test runs it
- T-0018 Document the lint tier and golangci-lint in the contributors guide and design/tech
- T-0019 Close I-0003 naming the lint tier that fixed it

## Notes

Cost of delay inputs set by flai from I-0003. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-09T17:07:36Z, 0 days before this story; under one cycle counts as one).

### Planning

Proposed fix, from I-0003's one instance (S-0002 had to run `make lint` by hand): add `scripts/lint.sh`, which runs golangci-lint over both modules with `.golangci.yml`. Point `make lint` at it, as `tooling.md` asks of Make targets. Then declare it as a `lint` tier in `system-flow.yaml`'s `tests`, in the `static` suite. It selects Go files, `go.mod`, `go.sum`, `go.work`, `.golangci.yml`, and the script itself. The move to review verifies `static`, so every close-out that changes Go code runs the linter.

Touches. `flai touches suggest` had nothing to start from, because the story declared no touches. Every touch comes from the layout and the fix above:

- `scripts/lint.sh`, `Makefile`, `scripts/README.md`: layout. The new script, the `lint` target that calls it, and the scripts index.
- `system-flow.yaml`: layout. The `tests` list where the tier is declared.
- `docs/contributors/index.md`: layout. Its prerequisites table and its "Test tiers in the story workflow" table name the tiers.
- `design/tech/golangci-lint.md`, `design/tech/README.md`: design. golangci-lint becomes a tool the close-out needs, and `documentation.md` asks for a tech file per tool. CI pins v2.12.2, while `make tools` installs `@latest`.
- `design/issues/I-0003-…md`: declared by criterion 2. `flai issue close` writes it.

Forecast: 1h, from `flai forecast` (planning.default_duration; not enough history). The work is four small tasks, so 1h stands.

Cost of delay: `flai cod S-0006` gives no value until `planning.hour_rate` is set, so it is asked on TH-0007. The input, `time_lost_per_cycle` 5m, is flai's from I-0003 and is left as it was.

No `after`: this story reads no output of another open story.
