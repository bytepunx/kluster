---
id: S-0010
type: story
nature: improvement
title: flai test on a Go path starts the cluster tier's real k3d cluster
status: backlog
owner: alex
created: 2026-12-10T21:38:08Z
updated: 2026-12-10T21:38:08Z
transitions: []
tags: []
agent:
  harness: claude-code
draft: true
cost_of_delay:
  inputs:
    time_lost_per_cycle: 3m
    by: flai
    at: 2026-12-10T21:38:08Z
---
# S-0010 flai test on a Go path starts the cluster tier's real k3d cluster

## Goal

This story remediates [I-0004](../../../design/issues/I-0004-flai-test-on-a-go-path-starts-the-cluster-tier-s-real-k3d-cluster.md), "flai test on a Go path starts the cluster tier's real k3d cluster". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0004 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0004 is closed with `flai issue close I-0004 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0004. time_lost_per_cycle 3m: 3m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-10T20:52:21Z, 0 days before this story; under one cycle counts as one).
