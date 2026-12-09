---
id: S-0006
type: story
nature: improvement
title: The manifest declares no lint tier, so flai test and the close-out never run make lint
status: backlog
owner: alex
created: 2026-12-09T17:16:09Z
updated: 2026-12-09T17:16:09Z
transitions: []
tags: []
agent:
  harness: claude-code
draft: true
cost_of_delay:
  inputs:
    time_lost_per_cycle: 5m
    by: flai
    at: 2026-12-09T17:16:09Z
---
# S-0006 The manifest declares no lint tier, so flai test and the close-out never run make lint

## Goal

This story remediates [I-0003](../../../design/issues/I-0003-the-manifest-declares-no-lint-tier-so-flai-test-and-the-close-out-never-run.md), "The manifest declares no lint tier, so flai test and the close-out never run make lint". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0003 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0003 is closed with `flai issue close I-0003 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0003. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-09T17:07:36Z, 0 days before this story; under one cycle counts as one).
