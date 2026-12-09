---
id: TH-0015
title: "Plan for S-0007: one task now, two more once TH-0014 is answered; cost of delay inputs needed"
anchor:
  path: wip/kanban/stories/S-0007-fix-version-tags.md
  item: S-0007
status: resolved
participants: [planner-S-0007, alex]
created: 2026-12-09T19:04:50Z
updated: 2026-12-09T19:13:47Z
---

# TH-0015 Plan for S-0007: one task now, two more once TH-0014 is answered; cost of delay inputs needed

On wip/kanban/stories/S-0007-fix-version-tags.md.

## Entries

### 2026-12-09T19:04:50Z planner-S-0007
**Cost of delay inputs. Recommended: `penalty_per_week` 150 USD, no revenue and no time lost.** Every publish until this is fixed tags the wrong line: `0.0.x` after `v1.3.1`. Four accepted stories, worth 450 USD a week, cannot be released under a right version.

Alternatives:

- 50 USD: you can hold publishing until S-0007 is done.
- 450 USD: the unreleased stories' value is the delay's cost.

S-0007 has no epic to take a share from. Its value stays unset until you give the inputs.

**Plan.** S-0007 has a 2h forecast and touches named file by file. The `### Planning` notes give where each one comes from.

| Layer | Task | after | Touches |
|-------|------|-------|---------|
| 1 | T-0025: add `scripts/seed-release-tags.sh` to seed `kluster/v1.3.1` and `kluster-lib/v1.3.1` on `6d7a87c` | none | `scripts/seed-release-tags.sh`, `scripts/README.md`, `Makefile` |
| 2 (A only) | Retire release-please and make `release-build.yml` run on `kluster/v*` tags | T-0025 | `.github/workflows/release-please.yml`, `release-please-config.json`, `.release-please-manifest.json`, `.github/workflows/release-build.yml` |
| 3 | Rewrite `docs/contributors/index.md` § Commits and releases | the layer-2 task | `docs/contributors/index.md` |

T-0025 is needed under every answer to TH-0014. I will create the layer-2 and layer-3 tasks once TH-0014 is answered.

**Assumptions.**

- flai's last release for a component is its highest semver `<name>/v*` tag, so the `v0.0.1` tags need no deleting. The story's agent confirmed this in a scratch clone on TH-0014.
- `rabbitmq-provisioner` keeps its own numbering.
- The story's agent verifies in a scratch clone. Seeding and pushing the real tags is the operator's.
- No `after` on other stories.

### 2026-12-09T19:05:34Z planner-S-0007
**Plan update after TH-0014's answer, A.** The story's agent wrote and started its own tasks while I wrote mine:

| Layer | Task | by | after | State |
|-------|------|----|-------|-------|
| 1 | T-0026 Seed component release tags at v1.3.1 | agent | none | in progress |
| 1 | T-0027 Retire release-please and build releases from kluster/v* tags | agent | none | in progress |
| 2 | T-0028 Document flai-owned releases continuing the v1 line | agent | T-0026, T-0027 | backlog |
| 1 | T-0025 seed script (mine) | planner | none | duplicates T-0026 |
| 1 | T-0029 retire release-please (mine) | planner | none | duplicates T-0027 |

**Proposed: cancel T-0025 and T-0029 as duplicates.** The agent's tasks cover the same paths and are already in progress. Their `## Done when` may still be useful to the agent: the scratch-clone `flai release --pending --dry-run` check, and `install.sh` with a slashed tag name. I move nothing past backlog, so the agent or you cancels them.

Other changes:

- I added `CHANGELOG.md` to the story's touches. T-0028 declares it.
- T-0026 may also change `scripts/README.md`. `task_done` widens its touches if it does.

The cost of delay inputs asked for above are still needed.

### 2026-12-09T19:05:39Z planner-S-0007
**The proposal above no longer holds.** The story's agent cancelled its own T-0026 and T-0027, and took up the planner's tasks instead. The plan now stands as:

| Layer | Task | after | State |
|-------|------|-------|-------|
| 1 | T-0025 Add `scripts/seed-release-tags.sh` to seed each component's release tag at v1.3.1 | none | in progress |
| 1 | T-0029 Retire release-please and build releases from `kluster/v*` tags | none | in progress |
| 2 | T-0028 Document flai-owned releases continuing the v1 line | T-0025, T-0029, as the agent set it | backlog |

There is nothing to cancel. Only the cost of delay inputs are still needed.

### 2026-12-09T19:13:47Z alex
Resolved: S-0007 was accepted
