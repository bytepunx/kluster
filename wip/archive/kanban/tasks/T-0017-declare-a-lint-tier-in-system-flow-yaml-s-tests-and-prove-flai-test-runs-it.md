---
id: T-0017
type: task
nature: improvement
title: Declare a lint tier in system-flow.yaml's tests and prove flai test runs it
status: done
parent: S-0006
owner: alex
created: 2026-12-09T17:17:58Z
updated: 2026-12-10T20:52:11Z
transitions:
  - to: ready
    at: 2026-12-10T20:48:57Z
    by: agent-S-0006
  - to: in-progress
    at: 2026-12-10T20:48:58Z
    by: agent-S-0006
  - to: done
    at: 2026-12-10T20:52:11Z
    by: agent-S-0006
stream: S-0006
tags: [tooling, lint, testing]
touches: [system-flow.yaml]
after: [T-0016]
usage:
  source: log
  seconds: 193
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 10
      output: 1867
      cache_read: 598596
      cache_write: 22262
      cost: 0.3352
---
# T-0017 Declare a lint tier in system-flow.yaml's tests and prove flai test runs it

## Work

Add a `lint` tier to the `tests` list in `system-flow.yaml`. It runs `[scripts/lint.sh]` with `format: plain` and `suite: static`. Its `paths` are `**/*.go`, `**/go.mod`, `**/go.sum`, `go.work`, `go.work.sum`, `.golangci.yml`, and `scripts/lint.sh`. Exclude `**/testdata/**` and `.flai-cache/**`. Place it after `markdown` and before `test`, so the tiers stay cheapest first. `static` is in the suites the move to review verifies, so the close-out then runs it. Edit only the `tests` list and keep every other key as it is. If `flai guard` refuses the edit, ask on a thread on S-0006. This task waits for T-0016, because the tier runs the script that T-0016 writes.

## Done when

- `flai check --strict` passes with the new tier.
- `flai test kluster-lib/` on a Go file lists the `lint` tier and runs it, and it passes. This is the test that reproduces I-0003: before this change, the same command ran no lint tier.
- `flai test` on a markdown-only path does not select `lint`.
- With a deliberate lint finding in a scratch Go file, `flai test` on that file fails at the `lint` tier. Remove the file afterwards.

## Notes
