---
id: T-0020
type: task
nature: remediation
title: Restore S-0003's task list so flai check reports no item.parent-list
status: done
parent: S-0005
owner: alex
created: 2026-12-09T17:18:18Z
updated: 2026-12-10T20:46:51Z
transitions:
  - to: ready
    at: 2026-12-10T20:46:45Z
    by: agent-S-0005
  - to: in-progress
    at: 2026-12-10T20:46:45Z
    by: agent-S-0005
  - to: done
    at: 2026-12-10T20:46:51Z
    by: agent-S-0005
stream: S-0005
tags: [wip]
usage:
  source: log
  seconds: 6
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1
      output: 220
      cache_read: 48483
      cache_write: 6005
      cost: 0.0621
---
# T-0020 Restore S-0003's task list so flai check reports no item.parent-list

## Work

Run `flai check --strict` in the main checkout and record the `item.parent-list` findings on S-0003, if any remain: this is the reproduction. S-0003 is in progress, so message its agent first and agree who writes the list. Then restore the four lines under S-0003's `## Tasks` through flai (`flai edit S-0003` or the MCP tool `item_edit` with its hash), in the words the stash `ceb40e2` holds:

- T-0001 Pin spire and spire-crds from the hardened chart repository in the version catalog
- T-0002 Install spire-crds then spire from the hardened charts with values checked against the chart
- T-0003 Prove SVID issuance and Signet's socket wiring on a real cluster with the hardened SPIRE
- T-0004 Document the hardened SPIRE charts and the one-time charts update

Use the tasks' current titles if they have changed. Change nothing else in S-0003. If S-0003's agent has restored the list already, record that and change nothing.

This task waits for none.

## Done when

- `flai check --strict` in the main checkout reports no `item.parent-list` on S-0003.
- S-0003's `## Tasks` lists each of its child tasks, and nothing else in S-0003 changed.
- The findings before and after are written in the story's narrative.

## Notes
