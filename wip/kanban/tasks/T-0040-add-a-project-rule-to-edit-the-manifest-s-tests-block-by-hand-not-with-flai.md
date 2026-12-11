---
id: T-0040
type: task
nature: remediation
title: Add a project rule to edit the manifest's tests block by hand, not with flai manifest set tests
status: done
parent: S-0011
owner: alex
created: 2026-12-10T21:39:18Z
updated: 2026-12-10T23:03:45Z
transitions:
  - to: ready
    at: 2026-12-10T23:03:25Z
    by: agent-S-0011
  - to: in-progress
    at: 2026-12-10T23:03:25Z
    by: agent-S-0011
  - to: done
    at: 2026-12-10T23:03:45Z
    by: agent-S-0011
stream: S-0011
tags: [tooling]
touches: [design/conventions/tooling.md]
usage:
  source: log
  seconds: 20
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 6
      output: 1096
      cache_read: 302795
      cache_write: 14376
      cost: 0.1975
---
# T-0040 Add a project rule to edit the manifest's tests block by hand, not with flai manifest set tests

## Work

Read the operator's answer on S-0011's plan thread first: it may change or drop this task.

Check that the installed flai still has the defect. Copy `system-flow.yaml` and the folders flai needs into a scratch directory outside the repository, run `flai manifest set tests=<json>` there with the tiers the file already declares, and compare the comments. Never run it on the project's own manifest. If `flai guard` refuses the run, rely on flai's source instead, as the story's Planning notes describe, and say so in the narrative.

- If comments inside the list are lost, add one bullet under `## Project additions` in `design/conventions/tooling.md`: change the `tests` block of `system-flow.yaml` with `Edit` and then run `flai check --strict`, never with `flai manifest set tests` or a dashboard panel that runs it, because flai rewrites the whole list and drops the comments inside it. Link I-0005, and say the rule goes once a flai release keeps them. Bump `updated`.
- If they survive, write no rule. Record the flai version that keeps them in the narrative's decisions, for the issue's close.

It waits for no task.

## Done when

- The narrative records the flai version checked and what it did to the comments.
- `design/conventions/tooling.md` carries the rule below the marker and nothing above the marker changed, or the narrative says why no rule is needed.
- `flai check --strict` and `flai test design/conventions/tooling.md` pass.

## Notes
