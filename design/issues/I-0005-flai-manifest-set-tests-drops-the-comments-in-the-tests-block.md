---
id: I-0005
title: flai manifest set tests drops the comments in the tests block
class: defect
status: closed
count: 1
cost: 1m
first_reported: 2026-12-10T20:52:21Z
last_reported: 2026-12-10T20:52:21Z
updated: 2026-12-10T23:05:05Z
---

# I-0005 flai manifest set tests drops the comments in the tests block

## Description
flai manifest set tests drops the comments in the tests block

## Instances

### 2026-12-10T20:52:21Z
Story: S-0006.
flai manifest set tests=<json> rewrote the whole tests list and removed every comment in it, though its help says it keeps the comments. The agent restored the file and added the tier with an edit.

## Remediation

Story S-0011 remediates this issue, created from it at 2026-12-10T21:38:08Z.
Closed 2026-12-10T23:05:05Z: Avoided here, not fixed in flai. Cause: flai's testsLines (flai/internal/manifest/settings.go in system-flow) writes the tests list from its parsed tiers, which hold no comments; on flai 1.115.56 a run against a scratch copy of system-flow.yaml dropped all five comments inside the list. T-0040 added a rule in design/conventions/tooling.md to edit the tests block by hand, so nobody here runs the command that drops them. The fix in flai is system-flow's to make, and this story filed none there. No test: the defect is in flai's code, not kluster's.
