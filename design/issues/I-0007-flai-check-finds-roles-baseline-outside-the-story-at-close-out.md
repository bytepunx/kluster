---
id: I-0007
title: "flai check finds `roles.baseline` outside the story at close-out"
class: efficiency
status: open
count: 1
first_reported: 2026-12-13T11:11:15Z
last_reported: 2026-12-13T11:11:15Z
updated: 2026-12-13T11:55:14Z
---

# I-0007 flai check finds `roles.baseline` outside the story at close-out

## Description
flai check finds `roles.baseline` outside the story at close-out

## Instances

### 2026-12-13T11:11:15Z
Story: S-0012.
flai check found outside the story:
`design/workflows/roles/assistant.md`: design/workflows/roles/assistant.md is missing: flai runs the assistant from the baseline it carries; run flai upgrade to add the file from the template

## Remediation

Story S-0013 remediates this issue, created from it at 2026-12-13T11:55:14Z.
