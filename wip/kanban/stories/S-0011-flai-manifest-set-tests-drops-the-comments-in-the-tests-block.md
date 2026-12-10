---
id: S-0011
type: story
nature: remediation
title: flai manifest set tests drops the comments in the tests block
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
    time_lost_per_cycle: 1m
    by: flai
    at: 2026-12-10T21:38:08Z
---
# S-0011 flai manifest set tests drops the comments in the tests block

## Goal

This story remediates [I-0005](../../../design/issues/I-0005-flai-manifest-set-tests-drops-the-comments-in-the-tests-block.md), "flai manifest set tests drops the comments in the tests block". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0005 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0005 is closed with `flai issue close I-0005 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0005. time_lost_per_cycle 1m: 1m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-10T20:52:21Z, 0 days before this story; under one cycle counts as one).
