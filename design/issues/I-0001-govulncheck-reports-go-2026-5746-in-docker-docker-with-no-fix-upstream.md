---
id: I-0001
title: govulncheck reports GO-2026-5746 in docker/docker with no fix upstream
class: defect
status: open
count: 1
first_reported: 2026-12-09T16:00:36Z
last_reported: 2026-12-09T16:00:36Z
updated: 2026-12-09T16:00:36Z
---

# I-0001 govulncheck reports GO-2026-5746 in docker/docker with no fix upstream

## Description
govulncheck reports GO-2026-5746 in docker/docker with no fix upstream

## Instances

### 2026-12-09T16:00:36Z
Carried over on import from design/checklist.md (run 2026-07-05). GO-2026-5746: github.com/docker/docker PUT /containers/{id}/archive executes a container binary on the host. Pulled in transitively by k3d and kind's Docker client in both modules. No patched version exists upstream. ci.yml's govulncheck step is continue-on-error: true for this reason, since a permanently red required check trains people to ignore CI. Revisit when a fix ships: bump the dependency and make the govulncheck step required again.

## Remediation
