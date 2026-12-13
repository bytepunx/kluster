---
id: T-0046
type: task
nature: feature
title: Document the dex keys of kluster.yaml and the Dex addon's settings
status: done
parent: S-0012
owner: alex
created: 2026-12-13T10:40:59Z
updated: 2026-12-13T11:10:17Z
transitions:
  - to: ready
    at: 2026-12-13T11:08:13Z
    by: agent-S-0012
  - to: in-progress
    at: 2026-12-13T11:08:13Z
    by: agent-S-0012
  - to: done
    at: 2026-12-13T11:10:17Z
    by: agent-S-0012
stream: S-0012
tags: [docs, dex]
touches: [docs/users/index.md, design/system/profiles-and-addons.md]
after: [T-0044]
usage:
  source: log
  seconds: 124
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 20
      output: 5792
      cache_read: 1237891
      cache_write: 24594
      cost: 0.5445
---
# T-0046 Document the dex keys of kluster.yaml and the Dex addon's settings

## Work

Waits for T-0044, which settles the keys and their behaviour that this documents. It shares no file with T-0045 or T-0047, so it runs beside them.

- In `docs/users/index.md`, add the `dex:` block to the example under "Project config file", and a section saying what `redirect-uris` and `static-users` do, that they add to the defaults, and that a password is hashed with bcrypt at install. Keep "Default credentials (dev only)" true for `admin@example.com`.
- In `design/system/profiles-and-addons.md`, say that the `dex` addon builds its values from `ClusterConfig`, and where the settings come from.

## Done when

- Both documents describe the keys as T-0044 and T-0047 implement them, with their `updated` dates bumped.
- The markdown lint passes on both.

## Notes
