---
id: T-0037
type: task
nature: improvement
title: Describe the incomplete state and the resume in the user guide, changelog, and design
status: done
parent: S-0009
owner: alex
created: 2026-12-10T20:24:34Z
updated: 2026-12-10T20:53:36Z
transitions:
  - to: ready
    at: 2026-12-10T20:52:54Z
    by: agent-S-0009
  - to: in-progress
    at: 2026-12-10T20:52:54Z
    by: agent-S-0009
  - to: done
    at: 2026-12-10T20:53:36Z
    by: agent-S-0009
stream: S-0009
tags: [kluster, kluster-lib]
touches: [docs/users/index.md, CHANGELOG.md, design/system/overview.md, design/system/profiles-and-addons.md]
after: [T-0036]
usage:
  source: log
  seconds: 42
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 3
      output: 1859
      cache_read: 241913
      cache_write: 10130
      cost: 0.1589
---
# T-0037 Describe the incomplete state and the resume in the user guide, changelog, and design

## Work

Waits for T-0036, whose output the user guide shows.

- `docs/users/index.md`: under `kluster status`, the new columns, with an incomplete and an unknown cluster in the example; under `kluster up`, that running it again with the same settings finishes an incomplete cluster, that other settings or a complete cluster are refused, and that a cluster made before this release shows as unknown and is replaced with `kluster down`.
- `CHANGELOG.md`: a line in Unreleased.
- `design/system/overview.md`: "How `kluster up` runs" says a failure means `kluster down`. Say what is recorded and how a resume runs, in the diagram too, linking the ADR.
- `design/system/profiles-and-addons.md`: an addon's `Install` and a profile's `Configure` may run again on what an earlier run left, so each must be safe to repeat.

## Done when

- The four files say so, with `updated` bumped where they carry it.
- `scripts/lint-md.sh` and `flai check --strict` are clean.

## Notes
