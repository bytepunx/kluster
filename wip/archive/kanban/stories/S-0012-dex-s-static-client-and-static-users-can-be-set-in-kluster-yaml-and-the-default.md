---
id: S-0012
type: story
nature: feature
title: Dex's static client and static users can be set in kluster.yaml, and the default user's bcrypt hash is valid
status: done
owner: alex
created: 2026-12-13T10:39:42Z
updated: 2026-12-13T11:55:14Z
transitions:
  - to: ready
    at: 2026-12-13T11:03:44Z
    by: alex
  - to: in-progress
    at: 2026-12-13T11:04:04Z
    by: agent-S-0012
  - to: review
    at: 2026-12-13T11:11:26Z
    by: agent-S-0012
  - to: in-progress
    at: 2026-12-13T11:18:34Z
    by: alex
  - to: review
    at: 2026-12-13T11:32:48Z
    by: agent-S-0012
  - to: done
    at: 2026-12-13T11:55:14Z
    by: alex
tags: [kluster-lib, kluster]
topics: [dex, configuration]
touches: [kluster-lib/provider/provider.go, kluster-lib/addon/dex.go, kluster-lib/addon/dex_test.go, kluster-lib/cluster/state.go, kluster-lib/cluster/state_test.go, kluster/cmd/up.go, kluster/cmd/config.go, kluster/cmd/config_test.go, docs/users/index.md, design/system/profiles-and-addons.md, design/issues/I-0007-flai-check-finds-roles-baseline-outside-the-story-at-close-out.md, design/issues/summary.md, scripts/cluster.sh]
agent:
  harness: claude-code
usage:
  source: log
  seconds: 1319
  priced_by: harness
  turns:
    - day: 2026-12-13
      ceremony: 2
      hand_edits: 3
      work: 47
  subagents:
    - type: fork
      runs: 4
      calls: 23
      cost: 1.3218
      last: 2026-12-13T11:08:35Z
  models:
    - model: claude-opus-5-5
      input: 178
      output: 51669
      cache_read: 11042942
      cache_write: 219399
      cost: 4.8574
  strategic:
    - kind: planner
      seconds: 1475
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 94
          output: 23141
          cache_read: 4255117
          cache_write: 117499
          cost: 2.2542
    - kind: orchestrator
      seconds: 87
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 68
          output: 568
          cache_read: 1995399
          cache_write: 263579
          cost: 2.7211
cost_of_delay:
  inputs:
    time_lost_per_cycle: 30m
    by: alex
    at: 2026-12-13T10:43:10Z
  value: 75
  by: planner-S-0012
  at: 2026-12-13T11:04:10Z
forecast:
  duration: 1h
  delivery: 2026-12-13T11:45:00Z
  basis: "flai forecast's 14m (50 s per unit of size over 11 done stories, size 16) raised to 1h: four tasks of Go code and tests across kluster-lib and kluster, where the done stories it rests on were mostly docs and manifest changes."
  by: planner-S-0012
  at: 2026-12-13T10:42:01Z
---
# S-0012 Dex's static client and static users can be set in kluster.yaml, and the default user's bcrypt hash is valid

## Goal

Projects that use kluster's Dex add-on need to sign in from a browser on their own hosts. Today kluster-lib/addon/dex.go hard-codes the static client authstar's redirect URIs to `http://localhost:8080/auth/callback` and `http://localhost:3000/callback` (lines 38–40). kluster.yaml has no key to add more. The static user `admin@example.com` has the hash `$2a$10$2b2cU8CPhOTaGrs1HRQuAueS7JTT5ZHsHSzYxx5/XVBDNX5lWdD`. (line 46). That hash is 59 characters, so it is malformed, and nobody can sign in as that user. BroadKeep currently patches Secret dex after provisioning, and the next flai kluster up drops that patch.

## Acceptance criteria
- [x] kluster.yaml takes extra redirect URIs for Dex's static client, and Dex's config includes them after flai kluster up
- [x] kluster.yaml takes static users (email and either a bcrypt hash or a password kluster hashes), and Dex's config includes them
- [x] The default static user's hash is a valid 60-character bcrypt hash of its documented password
- [x] Running flai kluster up again keeps the settings
- [x] Tests cover the generated Dex config with and without the new settings
- [x] The kluster.yaml reference documents the new keys

## Tasks
- T-0044 kluster-lib renders Dex's values from ClusterConfig's Dex settings, with a valid default hash
- T-0045 The cluster's state marker records the Dex settings, so a resumed up keeps them
- T-0046 Document the dex keys of kluster.yaml and the Dex addon's settings
- T-0047 kluster up reads the dex block of kluster.yaml into ClusterConfig
- T-0048 The cluster tier proves Dex takes kluster.yaml's redirect URIs and static users on a live cluster

## Notes

This comes from BroadKeep TH-0334 and S-0258 (issue I-0021), where you chose option A (fix it upstream) under D-0007. Once a kluster release ships these settings, BroadKeep's S-0258 raises KLUSTER_MIN_VERSION, declares its two callbacks and the `smoke@broadkeep.local` user in its own kluster.yaml, and removes dex_register_callbacks from scripts/lib-portcullis.sh.

### Planning

Touches, all files, no folder:

| Path | Source | Why |
|------|--------|-----|
| `kluster-lib/addon/dex.go` | design (goal) | The values to build from config, and the hash to fix |
| `kluster-lib/addon/dex_test.go` | layout | New tests of the generated values (criterion 5) |
| `kluster-lib/provider/provider.go` | layout | `ClusterConfig` and `Validate` carry the Dex settings (ADR-0002) |
| `kluster-lib/cluster/state.go`, `kluster-lib/cluster/state_test.go` | layout | The state marker (ADR-0012) must record the settings so a resumed up keeps them (criterion 4) |
| `kluster/cmd/config.go`, `kluster/cmd/up.go`, `kluster/cmd/config_test.go` | layout | Where `kluster.yaml` is read and `ClusterConfig` built |
| `docs/users/index.md` | design | The kluster.yaml reference (criterion 6) |
| `design/system/profiles-and-addons.md` | design | The addon's design |

`flai touches suggest` co-change also listed `kluster-lib/cluster/cluster_test.go` (23%) and broad files such as `CLAUDE.md` and `README.md`; no criterion needs them, so they are left out. Tags `kluster-lib` and `kluster` name the two components it delivers to.

Forecast: `flai forecast` gave 14m (50 s per unit of size over 11 done stories, size 16). Raised to 1h, because this is Go code and tests across two modules in four tasks, while the done stories behind the median were mostly docs and manifest edits.

Cost of delay: 75 USD a week, as `flai cod` works it out from the operator's `time_lost_per_cycle: 30m` (TH-0024) and `planning.hour_rate: 150` (TH-0025), at one cycle a week. It stands unadjusted: the only cost of waiting is BroadKeep's re-patching of Secret dex, which the input already measures.

No `after`: the story reads nothing another open story writes.

### Live-cluster verification

After the operator sent the story back on TH-0026, T-0048 added Dex checks to the cluster tier, `scripts/cluster.sh`. Its second cluster now has the `dex` addon and a `kluster.yaml` whose `dex:` block adds a redirect URI and two users, one by password and one by hash. `flai test cluster` passed in 11m26s on 2026-12-13 and proved:

- Secret `dex/dex` holds the added URI, the default URIs, both users, and the default user (criteria 1, 2).
- Both added users and `admin@example.com` / `password` sign in through Dex's authorization-code flow and are redirected to the added URI with a code, and a wrong password is refused (criteria 1, 2, 3).
- The first `kluster up` is killed partway, and a second run with the same file finishes the cluster with the settings in place (criterion 4).
- 2026-12-13T11:18:34Z: moved to in-progress: criteria 1 and 2 must be completed
