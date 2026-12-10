---
id: S-0008
type: story
nature: remediation
title: A pin file from before 1.4.0 makes kluster up install spire 0.13.0 under the hardened values, so the agent health wait times out
status: done
owner: alex
created: 2026-12-09T20:30:09Z
updated: 2026-12-10T20:35:37Z
transitions:
  - to: ready
    at: 2026-12-10T20:21:09Z
    by: alex
  - to: in-progress
    at: 2026-12-10T20:21:13Z
    by: agent-S-0008
  - to: review
    at: 2026-12-10T20:23:17Z
    by: agent-S-0008
  - to: done
    at: 2026-12-10T20:35:37Z
    by: alex
tags: [kluster-lib]
topics: [spire]
touches: [kluster-lib/versions/versions.go, kluster-lib/versions/versions_test.go, docs/users/index.md, CHANGELOG.md, design/system/profiles-and-addons.md]
agent:
  harness: claude-code
usage:
  source: log
  seconds: 127
  priced_by: harness
  turns:
    - day: 2026-12-10
      test_runs: 1
      work: 11
  models:
    - model: claude-opus-5-5
      input: 28
      output: 7880
      cache_read: 1190027
      cache_write: 125550
      cost: 1.4001
  strategic:
    - kind: planner
      seconds: 5571
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 50
          output: 12305
          cache_read: 1721317
          cache_write: 85075
          cost: 1.2712
    - kind: orchestrator
      seconds: 28
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 33
          output: 281
          cache_read: 882548
          cache_write: 181086
          cost: 1.0125
forecast:
  duration: 45m
  delivery: 2026-12-10T04:25:00Z
  basis: "flai forecast's 15m (median 95 s per unit over 5 done stories, size 9) raised to 45m for a Go change with new tests in kluster-lib/versions plus three documents; delivery moved 30m later to match."
  by: planner-S-0008
  at: 2026-12-10T02:33:54Z
---
# S-0008 A pin file from before 1.4.0 makes kluster up install spire 0.13.0 under the hardened values, so the agent health wait times out

## Goal

S-0003 moved the `spire` addon to SPIFFE's hardened charts (`spire` 0.31.1, `spire-crds` 0.6.1) and rewrote its values and its readiness check for them: `Ready` now probes the agent's health endpoint on port 9982 (`spireAgentHealthz`). But a user whose `~/.config/kluster/chart-versions.yaml` was written before 1.4.0 still pins `spire: 0.13.0` and no `spire-crds`. `versions.Ensure` only warns ("pins no version for spire-crds — run kluster charts update") and goes on, so `kluster up` installs the old 0.13.0 chart (SPIRE 1.7.2) under the hardened values, its agent serves health on 9980, and `Ready` polls 9982 until `spire: agent health endpoint: context deadline exceeded`. The cluster is left half made: cert-manager and SPIRE only, with no signet, RabbitMQ, Dex, Postgres, or ClickHouse.

Seen on 2026-12-09 by authstar: its first `kluster up --profile authstar` after installing kluster 1.4.0 failed this way, and passed once the pin file was changed by hand to `spire: 0.31.1` and `spire-crds: 0.6.1`. Every user who upgrades from 1.3.x with an existing pin file will hit it, and the warning does not say the pinned `spire` itself is unusable.

Make kluster never install a `spire` chart its own values and readiness check do not support: a pin file from before the hardened charts must be brought forward, or refused with a message that names the fix, before any cluster is created.

## Acceptance criteria
- [x] With a pin file that pins `spire: 0.13.0` and no `spire-crds` (the `oldPinFile` fixture), `kluster up` does not install SPIRE 0.13.0: either it pins `spire` and `spire-crds` to the hardened catalog's versions and says so, or it stops before creating the cluster, naming the pin file, the stale `spire` version, and `kluster charts update`.
- [x] A `spire` pin below the oldest hardened chart the addon supports is treated as stale even when `spire-crds` is present, and a pin file missing `spire-crds` is never installed with `spire-crds` unpinned ("installing latest available (unpinned)").
- [x] The behaviour is covered by tests in `kluster-lib/versions` (and `kluster-lib/addon` if the check lives there) that need no cluster.
- [x] Other addons' pins in the file are left as they are: the fix does not bump unrelated charts the way `kluster charts update` does.
- [x] docs/users/index.md and the changelog's Unreleased section describe the upgrade path from a 1.3.x pin file.

## Tasks
- T-0030 Bring a pre-hardened spire pin forward in versions.Ensure, with tests
- T-0031 Describe the upgrade path from a 1.3.x pin file in the user guide, changelog, and design

## Notes

Found while diagnosing authstar's failed `kluster up` on 2026-12-09 (`.flai-cache/kluster/up.log` in authstar). Related: S-0003, which added `versions.Missing` and the warning this story turns into a hard guarantee.

### Planning

Touches:

| Path | Source | Why |
|------|--------|-----|
| `kluster-lib/versions/versions.go` | declared | `Ensure` and `Missing` live here; the stale-pin check and the bring-forward go next to them, before `cluster.Up` creates anything. |
| `kluster-lib/versions/versions_test.go` | declared | Holds the `oldPinFile` fixture and the `Ensure` warning test this story replaces. |
| `docs/users/index.md` | declared | Its "Upgrading from a kluster that installed SPIRE from `spiffe/helm-charts`" paragraph describes today's warning. |
| `CHANGELOG.md` | declared | Unreleased section. |
| `design/system/profiles-and-addons.md` | design | Its chart-version pinning section says later runs reuse the file as is; the bring-forward changes that, and `documentation.md` asks the design to change in the same commit. |

Left out: `kluster-lib/addon/spire.go` and `kluster-lib/cluster/cluster.go`, which co-change and layout suggest. `cluster.Up` already calls `versions.Ensure` before the cluster is created and fails on its error, and `spire.go` reads `versions.For`, so neither needs to change if the check lives in `versions`. A task that finds otherwise widens its touches.

Figures:

- Forecast: `flai forecast` gave 15m from the median of five done stories. Raised to 45m: the change is Go code with new tests plus three documents, and S-0003, the closest story, was larger than the median. Delivery moved 30m later to match.
- Cost of delay: no value yet. The story has no inputs and no epic, and `planning.hour_rate` is unset (TH-0007). Asked on the plan's thread.

No `after`: the story reads nothing an open story writes. S-0003, whose `versions.Missing` it builds on, is done.
