---
id: S-0012
type: story
nature: feature
title: Dex's static client and static users can be set in kluster.yaml, and the default user's bcrypt hash is valid
status: backlog
owner: alex
created: 2026-12-13T10:39:42Z
updated: 2026-12-13T10:43:10Z
transitions: []
tags: [kluster-lib, kluster]
topics: [dex, configuration]
touches: [kluster-lib/provider/provider.go, kluster-lib/addon/dex.go, kluster-lib/addon/dex_test.go, kluster-lib/cluster/state.go, kluster-lib/cluster/state_test.go, kluster/cmd/up.go, kluster/cmd/config.go, kluster/cmd/config_test.go, docs/users/index.md, design/system/profiles-and-addons.md]
agent:
  harness: claude-code
cost_of_delay:
  inputs:
    time_lost_per_cycle: 30m
    by: alex
    at: 2026-12-13T10:43:10Z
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
- [ ] kluster.yaml takes extra redirect URIs for Dex's static client, and Dex's config includes them after flai kluster up
- [ ] kluster.yaml takes static users (email and either a bcrypt hash or a password kluster hashes), and Dex's config includes them
- [ ] The default static user's hash is a valid 60-character bcrypt hash of its documented password
- [ ] Running flai kluster up again keeps the settings
- [ ] Tests cover the generated Dex config with and without the new settings
- [ ] The kluster.yaml reference documents the new keys

## Tasks
- T-0044 kluster-lib renders Dex's values from ClusterConfig's Dex settings, with a valid default hash
- T-0045 The cluster's state marker records the Dex settings, so a resumed up keeps them
- T-0046 Document the dex keys of kluster.yaml and the Dex addon's settings
- T-0047 kluster up reads the dex block of kluster.yaml into ClusterConfig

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

Cost of delay: no value yet. The story has no inputs and no epic, so `flai cod` cannot work one out; the inputs are asked for on the plan's thread.

No `after`: the story reads nothing another open story writes.
