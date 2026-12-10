---
id: T-0018
type: task
nature: improvement
title: Document the lint tier and golangci-lint in the contributors guide and design/tech
status: done
parent: S-0006
owner: alex
created: 2026-12-09T17:18:04Z
updated: 2026-12-10T20:52:13Z
transitions:
  - to: ready
    at: 2026-12-10T20:48:58Z
    by: agent-S-0006
  - to: in-progress
    at: 2026-12-10T20:48:58Z
    by: agent-S-0006
  - to: done
    at: 2026-12-10T20:52:13Z
    by: agent-S-0006
stream: S-0006
tags: [docs, lint]
touches: [docs/contributors/index.md, design/tech/golangci-lint.md, design/tech/README.md]
after: [T-0016]
usage:
  source: log
  seconds: 195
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
# T-0018 Document the lint tier and golangci-lint in the contributors guide and design/tech

## Work

In `docs/contributors/index.md`:

- Add `lint` (suite `static`) to the "Test tiers in the story workflow" table.
- Say that `make lint` runs `scripts/lint.sh`.
- Bump `updated`.

Add `design/tech/golangci-lint.md`, with front matter and a table of version and where it is used. Say why golangci-lint is used and how it is configured (`.golangci.yml`, version 2). Record the version drift: CI pins v2.12.2 in `.github/workflows/ci.yml`, while `make tools` installs `@latest`. Add its row to `design/tech/README.md`.

This task waits for T-0016, because it documents the script T-0016 writes. It runs together with T-0017: the two change different files, and the tier's name and suite are fixed in this plan.

## Done when

- The contributors guide names the `lint` tier and its suite.
- `design/tech/golangci-lint.md` exists, and `design/tech/README.md` links it.
- The `markdown` tier passes on the three files.

## Notes
