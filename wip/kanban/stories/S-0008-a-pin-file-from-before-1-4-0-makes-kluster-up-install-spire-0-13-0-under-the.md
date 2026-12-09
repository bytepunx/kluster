---
id: S-0008
type: story
nature: remediation
title: A pin file from before 1.4.0 makes kluster up install spire 0.13.0 under the hardened values, so the agent health wait times out
status: backlog
owner: alex
created: 2026-12-09T20:30:09Z
updated: 2026-12-09T20:30:09Z
transitions: []
tags: [kluster-lib]
topics: [spire]
touches: [kluster-lib/versions/versions.go, kluster-lib/versions/versions_test.go, docs/users/index.md, CHANGELOG.md]
agent:
  harness: claude-code
---
# S-0008 A pin file from before 1.4.0 makes kluster up install spire 0.13.0 under the hardened values, so the agent health wait times out

## Goal

S-0003 moved the `spire` addon to SPIFFE's hardened charts (`spire` 0.31.1, `spire-crds` 0.6.1) and rewrote its values and its readiness check for them: `Ready` now probes the agent's health endpoint on port 9982 (`spireAgentHealthz`). But a user whose `~/.config/kluster/chart-versions.yaml` was written before 1.4.0 still pins `spire: 0.13.0` and no `spire-crds`. `versions.Ensure` only warns ("pins no version for spire-crds — run kluster charts update") and goes on, so `kluster up` installs the old 0.13.0 chart (SPIRE 1.7.2) under the hardened values, its agent serves health on 9980, and `Ready` polls 9982 until `spire: agent health endpoint: context deadline exceeded`. The cluster is left half made: cert-manager and SPIRE only, with no signet, RabbitMQ, Dex, Postgres, or ClickHouse.

Seen on 2026-12-09 by authstar: its first `kluster up --profile authstar` after installing kluster 1.4.0 failed this way, and passed once the pin file was changed by hand to `spire: 0.31.1` and `spire-crds: 0.6.1`. Every user who upgrades from 1.3.x with an existing pin file will hit it, and the warning does not say the pinned `spire` itself is unusable.

Make kluster never install a `spire` chart its own values and readiness check do not support: a pin file from before the hardened charts must be brought forward, or refused with a message that names the fix, before any cluster is created.

## Acceptance criteria
- [ ] With a pin file that pins `spire: 0.13.0` and no `spire-crds` (the `oldPinFile` fixture), `kluster up` does not install SPIRE 0.13.0: either it pins `spire` and `spire-crds` to the hardened catalog's versions and says so, or it stops before creating the cluster, naming the pin file, the stale `spire` version, and `kluster charts update`.
- [ ] A `spire` pin below the oldest hardened chart the addon supports is treated as stale even when `spire-crds` is present, and a pin file missing `spire-crds` is never installed with `spire-crds` unpinned ("installing latest available (unpinned)").
- [ ] The behaviour is covered by tests in `kluster-lib/versions` (and `kluster-lib/addon` if the check lives there) that need no cluster.
- [ ] Other addons' pins in the file are left as they are: the fix does not bump unrelated charts the way `kluster charts update` does.
- [ ] docs/users/index.md and the changelog's Unreleased section describe the upgrade path from a 1.3.x pin file.

## Tasks

## Notes

Found while diagnosing authstar's failed `kluster up` on 2026-12-09 (`.flai-cache/kluster/up.log` in authstar). Related: S-0003, which added `versions.Missing` and the warning this story turns into a hard guarantee.
