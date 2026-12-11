---
id: T-0043
type: task
nature: remediation
title: Remove the tests-block rule and correct I-0005, flai 1.115.60 keeping the comments
status: done
parent: S-0011
owner: alex
created: 2026-12-11T05:11:49Z
updated: 2026-12-11T05:11:50Z
transitions:
  - to: ready
    at: 2026-12-11T05:11:49Z
    by: agent-S-0011
  - to: in-progress
    at: 2026-12-11T05:11:49Z
    by: agent-S-0011
  - to: done
    at: 2026-12-11T05:11:50Z
    by: agent-S-0011
stream: S-0011
tags: []
touches: [design/issues/I-0005-flai-manifest-set-tests-drops-the-comments-in-the-tests-block.md]
usage:
  source: log
  seconds: 1
  estimated: true
  priced_by: harness
  models: []
---
# T-0043 Remove the tests-block rule and correct I-0005, flai 1.115.60 keeping the comments

## Work

flai 1.115.60 keeps the comments in the `tests` block, as alex asked on TH-0023 to check. Take the avoidance rule T-0040 added out of `design/conventions/tooling.md`, and correct the closing reason in I-0005.

## Done when

- `design/conventions/tooling.md` is as the main branch has it.
- I-0005 says which flai release fixed it and how that was checked.

## Notes
