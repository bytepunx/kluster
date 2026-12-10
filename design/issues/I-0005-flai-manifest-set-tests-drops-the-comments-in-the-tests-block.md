---
id: I-0005
title: flai manifest set tests drops the comments in the tests block
class: defect
status: open
count: 1
cost: 1m
first_reported: 2026-12-10T20:52:21Z
last_reported: 2026-12-10T20:52:21Z
updated: 2026-12-10T21:38:08Z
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
