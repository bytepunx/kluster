---
id: T-0021
type: task
nature: remediation
title: Add a project rule that the main checkout is never stashed or switched while flai holds wip changes
status: done
parent: S-0005
owner: alex
created: 2026-12-09T17:18:21Z
updated: 2026-12-10T20:46:50Z
transitions:
  - to: ready
    at: 2026-12-10T20:46:45Z
    by: agent-S-0005
  - to: in-progress
    at: 2026-12-10T20:46:45Z
    by: agent-S-0005
  - to: done
    at: 2026-12-10T20:46:50Z
    by: agent-S-0005
stream: S-0005
tags: [conventions]
touches: [design/conventions/git.md]
usage:
  source: log
  seconds: 5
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
# T-0021 Add a project rule that the main checkout is never stashed or switched while flai holds wip changes

## Work

Under `## Project additions` in `design/conventions/git.md`, add one rule: in the main checkout, never `git stash`, `git checkout`, or `git switch` a branch while flai has uncommitted changes under `wip/`; commit them first, or stop `flai serve`. Give the reason in one sentence: flai writes work items there uncommitted, and the stash of 2026-12-09 took S-0003's task list (I-0002). The baseline already forbids `git stash` in a worktree; this extends it to the main checkout, where people work too. Bump the file's `updated`.

This task waits for none: it shares no path with T-0020.

## Done when

- `design/conventions/git.md` has the rule under `## Project additions`, citing I-0002, and its `updated` is today.
- The markdown lint and `flai check --strict` pass on the file.

## Notes
