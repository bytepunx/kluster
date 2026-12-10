---
id: I-0004
title: flai test on a Go path starts the cluster tier's real k3d cluster
class: efficiency
status: closed
count: 1
cost: 3m
first_reported: 2026-12-10T20:52:21Z
last_reported: 2026-12-10T20:52:21Z
updated: 2026-12-10T23:05:11Z
---

# I-0004 flai test on a Go path starts the cluster tier's real k3d cluster

## Description
flai test on a Go path starts the cluster tier's real k3d cluster

## Instances

### 2026-12-10T20:52:21Z
Story: S-0006.
The cluster tier selects `kluster/**` and `kluster-lib/**`, so the flai test an agent runs between tasks on a Go file goes on past the test tier and brings up a k3d cluster, for minutes, though docs/contributors/index.md says a story's agent needs no Docker. Passing --suite static or --suite behavior avoids it.

## Remediation

Story S-0010 remediates this issue, created from it at 2026-12-10T21:38:08Z.
Closed 2026-12-10T23:05:11Z: S-0010: the cluster tier in system-flow.yaml is now all_only, so flai test on a Go path leaves it out, while flai verify still runs it on entering review and at acceptance.
