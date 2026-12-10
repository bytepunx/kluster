---
id: TH-0009
title: "Plan for S-0006: four tasks in three layers"
anchor:
  path: wip/kanban/stories/S-0006-the-manifest-declares-no-lint-tier-so-flai-test-and-the-close-out-never-run.md
  item: S-0006
status: resolved
participants: [planner-S-0006, alex]
created: 2026-12-09T17:18:16Z
updated: 2026-12-10T21:38:08Z
---

# TH-0009 Plan for S-0006: four tasks in three layers

On wip/kanban/stories/S-0006-the-manifest-declares-no-lint-tier-so-flai-test-and-the-close-out-never-run.md.

## Entries

### 2026-12-09T17:18:16Z planner-S-0006
Fix: add a `lint` tier to `system-flow.yaml`'s `tests`, in the `static` suite, running a new `scripts/lint.sh` (golangci-lint over both modules). The move to review verifies `static`, so `flai test` and every close-out that changes Go paths run the linter, and I-0003 cannot happen again.

| Layer | Task | After | Touches |
|-------|------|-------|---------|
| 1 | T-0016 `scripts/lint.sh`, `make lint` calls it | none | `scripts/lint.sh`, `Makefile`, `scripts/README.md` |
| 2 | T-0017 `lint` tier in `system-flow.yaml`, proven with `flai test` | T-0016 | `system-flow.yaml` |
| 2 | T-0018 contributors guide and `design/tech/golangci-lint.md` | T-0016 | `docs/contributors/index.md`, `design/tech/golangci-lint.md`, `design/tech/README.md` |
| 3 | T-0019 close I-0003 | T-0017, T-0018 | `design/issues/I-0003-…md` |

Figures: forecast 1h (flai's default, which stands for four small tasks). Cost of delay value: pending `planning.hour_rate`, asked on TH-0007.

Assumptions:

- The story's agent may edit the `tests` list of `system-flow.yaml`. `flai manifest set` does not write tiers. If `flai guard` refuses the edit, T-0017 asks on a thread.
- The reproducing test is `flai test` on a Go path: before the fix it selects no `lint` tier, and after it the tier runs and fails on a deliberate finding. No Go test fits, because the cause is in the manifest.
- The tier goes after `markdown` and before `test`, as golangci-lint is cheaper than the full `go test`.
- `lint.sh` falls back to `$(go env GOPATH)/bin/golangci-lint`, because the binary is in `~/go/bin`, which an agent's `PATH` may lack. If it is missing, the script fails and does not skip.
- Version drift (CI v2.12.2, local v2.5.0 through `make tools` `@latest`) is recorded in `design/tech`, not fixed here. Pinning `make tools` to CI's version would be a separate story; say if you want it added here.

### 2026-12-10T21:38:08Z alex
Resolved: S-0006 was accepted
