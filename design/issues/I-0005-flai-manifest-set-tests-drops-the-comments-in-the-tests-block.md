---
id: I-0005
title: flai manifest set tests drops the comments in the tests block
class: defect
status: closed
count: 1
cost: 1m
first_reported: 2026-12-10T20:52:21Z
last_reported: 2026-12-10T20:52:21Z
updated: 2026-12-11T05:11:49Z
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
Closed 2026-12-10T23:05:05Z: fixed in flai, by 1.115.60. On 1.115.56 `flai manifest set tests` still dropped all five comments inside the list, so S-0011 first closed this as avoided by a rule against the command; that rule is gone. On 1.115.60, run on a scratch copy of `system-flow.yaml`, it kept every comment when the same tiers were set again, when a tier was added and two were edited, and when the tiers were reordered and one removed. No test is kept here: the code is flai's, not kluster's.
