---
id: S-0004
type: story
nature: improvement
title: Postgres should allow configuration parameters
status: backlog
owner: alex
created: 2026-12-09T17:02:37Z
updated: 2026-12-09T17:02:37Z
transitions: []
tags: [kluster, kluster-lib]
touches: [kluster, kluster-lib]
agent:
  harness: claude-code
cost_of_delay:
  inputs:
    penalty_per_week: 450
    by: alex
    at: 2026-12-09T17:02:37Z
---
# S-0004 Postgres should allow configuration parameters

## Goal

Some uses of kluster (authstar) run into flakiness in integration tests using kluster due to its bitnami/postgres image's default nano profile limits. Kluster should allow profiles to supply their own sizing argument so that clusters created can serve their purpose rather than crashing due to timeouts caused by an under-specified postgres profile.

## Acceptance criteria
- [ ] Projects using kluster can provide their own profile sizing parameter for the postgres instance they get
- [ ] The size options are documented throughout documentation and examples

## Tasks

## Notes
