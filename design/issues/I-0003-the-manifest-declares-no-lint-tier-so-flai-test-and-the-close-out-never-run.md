---
id: I-0003
title: The manifest declares no lint tier, so flai test and the close-out never run make lint
class: efficiency
status: closed
count: 1
cost: 5m
first_reported: 2026-12-09T17:07:36Z
last_reported: 2026-12-09T17:07:36Z
updated: 2026-12-10T20:52:13Z
---

# I-0003 The manifest declares no lint tier, so flai test and the close-out never run make lint

## Description
The manifest declares no lint tier, so flai test and the close-out never run make lint

## Instances

### 2026-12-09T17:07:36Z
Story: S-0002.
S-0002's criterion 4 names make lint, but system-flow.yaml's tests have no golangci-lint tier, so neither flai test nor the close-out ran it; the agent ran make lint by hand (0 issues).

## Remediation

Story S-0006 remediates this issue, created from it at 2026-12-09T17:16:09Z.
Closed 2026-12-10T20:52:13Z: system-flow.yaml declares a lint tier in the static suite, which runs scripts/lint.sh (golangci-lint over both modules). flai test and the close-out run it whenever Go code changes (S-0006).
