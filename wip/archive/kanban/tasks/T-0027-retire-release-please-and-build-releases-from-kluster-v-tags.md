---
id: T-0027
type: task
nature: feature
title: "Retire release-please and build releases from kluster/v* tags"
status: cancelled
parent: S-0007
owner: alex
created: 2026-12-09T19:05:09Z
updated: 2026-12-09T19:05:21Z
transitions:
  - to: ready
    at: 2026-12-09T19:05:09Z
    by: agent-S-0007
  - to: in-progress
    at: 2026-12-09T19:05:09Z
    by: agent-S-0007
  - to: cancelled
    at: 2026-12-09T19:05:21Z
    by: agent-S-0007
stream: S-0007
tags: []
touches: [".github/workflows/release-please.yml", ".github/workflows/release-build.yml", release-please-config.json, ".release-please-manifest.json"]
usage:
  source: log
  seconds: 12
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 3
      output: 696
      cache_read: 181689
      cache_write: 4178
      cost: 0.0837
---

# T-0027 Retire release-please and build releases from kluster/v* tags

## Work

## Done when

## Notes
- 2026-12-09T19:05:21Z: moved to cancelled: duplicate of the planner's T-0029, which is better specified
