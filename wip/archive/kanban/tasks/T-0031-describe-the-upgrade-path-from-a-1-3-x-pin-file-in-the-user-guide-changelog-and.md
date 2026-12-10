---
id: T-0031
type: task
nature: remediation
title: Describe the upgrade path from a 1.3.x pin file in the user guide, changelog, and design
status: done
parent: S-0008
owner: alex
created: 2026-12-10T02:34:27Z
updated: 2026-12-10T20:22:33Z
transitions:
  - to: ready
    at: 2026-12-10T20:22:27Z
    by: agent-S-0008
  - to: in-progress
    at: 2026-12-10T20:22:27Z
    by: agent-S-0008
  - to: done
    at: 2026-12-10T20:22:33Z
    by: agent-S-0008
stream: S-0008
tags: [docs]
touches: [docs/users/index.md, CHANGELOG.md, design/system/profiles-and-addons.md]
after: [T-0030]
usage:
  source: log
  seconds: 6
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 3
      output: 723
      cache_read: 109211
      cache_write: 11522
      cost: 0.1285
---
# T-0031 Describe the upgrade path from a 1.3.x pin file in the user guide, changelog, and design

## Work

Rewrite the paragraph "Upgrading from a kluster that installed SPIRE from `spiffe/helm-charts`" in `docs/users/index.md` to say what `kluster up` now does with a 1.3.x pin file: which pins it changes, what it prints, that other pins stay, and that `kluster charts update` still refreshes everything.

Add a line under `## Unreleased` in `CHANGELOG.md` naming the fix and S-0008.

In the chart-version pinning section of `design/system/profiles-and-addons.md`, say that `Ensure` brings a `spire` pin below the supported floor, or a missing `spire-crds`, forward to the hardened versions and leaves the rest of the file as it is. Bump the document's `updated`.

Waits for T-0030: the three documents describe the behaviour and the message that task settles.

## Done when

- The three documents describe the behaviour T-0030 shipped, in its words.
- The project's markdown lint passes on them.

## Notes
