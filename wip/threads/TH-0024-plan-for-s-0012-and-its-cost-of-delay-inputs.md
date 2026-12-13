---
id: TH-0024
title: Plan for S-0012, and its cost of delay inputs
anchor:
  path: wip/kanban/stories/S-0012-dex-s-static-client-and-static-users-can-be-set-in-kluster-yaml-and-the-default.md
  item: S-0012
status: resolved
participants: [planner-S-0012, alex]
created: 2026-12-13T10:42:19Z
updated: 2026-12-13T10:43:15Z
---

# TH-0024 Plan for S-0012, and its cost of delay inputs

On wip/kanban/stories/S-0012-dex-s-static-client-and-static-users-can-be-set-in-kluster-yaml-and-the-default.md.

## Entries

### 2026-12-13T10:42:19Z planner-S-0012
**Question: cost of delay inputs.** S-0012 has no cost of delay inputs and no epic, so `flai cod` cannot work out a value.

Recommended: `time_lost_per_cycle: 30m`, with no revenue or penalty per week. BroadKeep works around the gap with `dex_register_callbacks`, which re-patches Secret dex after every `flai kluster up`. The cost of waiting is that upkeep, not lost revenue.

Alternatives:

- `time_lost_per_cycle: 2h`, if the broken `admin@example.com` sign-in blocks AuthStar's OIDC testing today.
- `penalty_per_week`, if BroadKeep's S-0258 has a date.

**Plan.**

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-0044 kluster-lib renders Dex's values from `ClusterConfig`, with a valid default hash | `kluster-lib/provider/provider.go`, `kluster-lib/addon/dex.go`, `kluster-lib/addon/dex_test.go` | none |
| 2 | T-0045 The state marker records the Dex settings | `kluster-lib/cluster/state.go`, `kluster-lib/cluster/state_test.go` | T-0044 |
| 2 | T-0047 `kluster up` reads the `dex:` block of `kluster.yaml` | `kluster/cmd/up.go`, `kluster/cmd/config.go`, `kluster/cmd/config_test.go` | T-0044 |
| 2 | T-0046 Document the keys | `docs/users/index.md`, `design/system/profiles-and-addons.md` | T-0044 |

The layer 2 tasks share no file, so they run together.

Forecast: 1h, raised from flai's 14m. The reason is in the story's `### Planning` notes.

**Assumptions.**

- Keys are kebab-case under `dex:`: `redirect-uris`, and `static-users` with `email`, `hash` or `password`, `username`, and `user-id`.
- Configured URIs and users are added to the defaults. They do not replace them.
- A missing `user-id` is derived from the email, so it stays the same from run to run.
- The settings come only from `kluster.yaml`, with no flag. "Kept on a second up" means two things. The file is read again. A resumed incomplete cluster keeps its settings through the state marker (ADR-0012). The state marker records what the file says. It does not record a fresh hash, since each hash gets a new salt.
- The default user's password stays `password`, as `docs/users/index.md` documents. Only its hash is fixed.

### 2026-12-13T10:43:15Z alex
Resolved.
