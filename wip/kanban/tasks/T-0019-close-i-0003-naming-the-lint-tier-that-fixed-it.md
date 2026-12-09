---
id: T-0019
type: task
nature: remediation
title: Close I-0003 naming the lint tier that fixed it
status: backlog
parent: S-0006
owner: alex
created: 2026-12-09T17:18:08Z
updated: 2026-12-09T17:18:08Z
transitions: []
stream: S-0006
tags: [issues]
touches: [design/issues/I-0003-the-manifest-declares-no-lint-tier-so-flai-test-and-the-close-out-never-run.md]
after: [T-0017, T-0018]
---
# T-0019 Close I-0003 naming the lint tier that fixed it

## Work

Run `flai issue close I-0003 --reason "<reason>"`. The reason says that `system-flow.yaml` now declares a `lint` tier in the `static` suite, which runs `scripts/lint.sh` (golangci-lint). It also says that `flai test` and the close-out run that tier for Go paths. This task waits for T-0017 and T-0018, because the issue closes only once the tier is proven and documented.

## Done when

- `flai issue show I-0003` reports it closed, with that reason.
- `flai check --strict` passes.

## Notes
