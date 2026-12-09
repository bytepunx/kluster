---
id: T-0022
type: task
nature: remediation
title: Close I-0002 with the cause and what fixed it
status: backlog
parent: S-0005
owner: alex
created: 2026-12-09T17:18:26Z
updated: 2026-12-09T17:18:26Z
transitions: []
stream: S-0005
tags: [issues]
touches: [design/issues/I-0002-flai-check-finds-item-parent-list-outside-the-story-at-close-out.md, design/issues/summary.md]
after: [T-0020, T-0021]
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
