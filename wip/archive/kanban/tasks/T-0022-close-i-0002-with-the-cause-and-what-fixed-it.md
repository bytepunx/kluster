---
id: T-0022
type: task
nature: remediation
title: Close I-0002 with the cause and what fixed it
status: done
parent: S-0005
owner: alex
created: 2026-12-09T17:18:26Z
updated: 2026-12-10T20:47:22Z
transitions:
  - to: ready
    at: 2026-12-10T20:46:51Z
    by: agent-S-0005
  - to: in-progress
    at: 2026-12-10T20:46:51Z
    by: agent-S-0005
  - to: done
    at: 2026-12-10T20:47:22Z
    by: agent-S-0005
stream: S-0005
tags: [issues]
touches: [design/issues/I-0002-flai-check-finds-item-parent-list-outside-the-story-at-close-out.md, design/issues/summary.md]
after: [T-0020, T-0021]
usage:
  source: log
  seconds: 31
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 3
      output: 445
      cache_read: 98179
      cache_write: 12161
      cost: 0.1258
---
# T-0022 Close I-0002 with the cause and what fixed it

## Work

Run `flai check --strict` in the main checkout and confirm it reports no `item.parent-list`. Then close the issue:

```bash
flai issue close I-0002 --reason "<reason>"
```

The reason names the cause (a `git stash` in the main checkout on 2026-12-09 took S-0003's uncommitted task list), the fix (T-0020 restored the list; T-0021 added the project rule in `design/conventions/git.md`), and that no Go test fits, since the defect was in work-item data. It waits for T-0020 and T-0021 because the reason cites what both did.

## Done when

- I-0002's status is closed with that reason, and `design/issues/summary.md` no longer lists it as open.
- `flai check --strict` passes.

## Notes
