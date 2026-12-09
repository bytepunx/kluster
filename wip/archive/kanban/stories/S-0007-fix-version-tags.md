---
id: S-0007
type: story
nature: feature
title: Fix Version Tags
status: done
owner: alex
created: 2026-12-09T19:01:57Z
updated: 2026-12-09T19:13:47Z
transitions:
  - to: ready
    at: 2026-12-09T19:01:57Z
    by: alex
  - to: in-progress
    at: 2026-12-09T19:02:01Z
    by: agent-S-0007
  - to: review
    at: 2026-12-09T19:08:06Z
    by: agent-S-0007
  - to: done
    at: 2026-12-09T19:13:47Z
    by: alex
blocked:
  - from: 2026-12-09T19:03:40Z
    until: 2026-12-09T19:04:49Z
    reason: awaiting the operator on TH-0014
tags: [kluster, kluster-lib]
topics: [release]
touches: [scripts/seed-release-tags.sh, scripts/README.md, Makefile, docs/contributors/index.md, CHANGELOG.md, ".github/workflows/release-please.yml", release-please-config.json, ".release-please-manifest.json", ".github/workflows/release-build.yml", design/adrs/0010-flai-release-owns-kluster-s-version-line-continuing-release-please-s-v1-tags-as.md, design/adrs/README.md]
agent:
  harness: claude-code
usage:
  source: log
  seconds: 300
  priced_by: harness
  turns:
    - day: 2026-12-09
      hand_edits: 3
      work: 47
  models:
    - model: claude-opus-5-5
      input: 112
      output: 24543
      cache_read: 6402692
      cache_write: 147246
      cost: 2.9498
  strategic:
    - kind: planner
      seconds: 306
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 110
          output: 30420
          cache_read: 5848658
          cache_write: 150604
          cost: 2.9834
    - kind: orchestrator
      seconds: 52
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 70
          output: 592
          cache_read: 2062627
          cache_write: 228261
          cost: 2.1954
forecast:
  duration: 2h
  delivery: 2026-12-09T21:05:00Z
  basis: "Planner's figure over flai's 2m (median 100 s per size unit, size 1): a git-only seeding script checked in a scratch clone, then, under TH-0014's recommended answer A, the release workflows rewired and the contributors guide rewritten, about 30 to 45 minutes each."
  by: planner-S-0007
  at: 2026-12-09T19:04:20Z
---
# S-0007 Fix Version Tags

## Goal

The versions that already were published before we imported need to be respected. Do not start fresh tags (it looked like the last publish was tagged incorrectly) but begin incrementing from the latest release.

## Acceptance criteria
- [x] The next tags increment from the existing, previously published tags

## Tasks
- T-0025 Add scripts/seed-release-tags.sh to seed each component's release tag at v1.3.1
- T-0026 Seed component release tags at v1.3.1
- T-0027 Retire release-please and build releases from kluster/v* tags
- T-0028 Document flai-owned releases continuing the v1 line
- T-0029 Retire release-please and build releases from kluster/v* tags

## Notes

### Planning

What is there now:

- Before the import, release-please tagged the whole repository `vX.Y.Z`. The latest tag is `v1.3.1` (commit `6d7a87c`), recorded in `.release-please-manifest.json`.
- flai tags each component `<name>/vX.Y.Z`. It takes a component's last release to be its highest semver `<name>/v*` tag (`CurrentVersion` in flai's `internal/release/release.go`), so it never sees `v1.3.1`. The first publish after the import made `kluster/v0.0.1` and `kluster-lib/v0.0.1` at `218aec3`, the commit `origin/main` is on.
- Annotated `kluster/v1.3.1` and `kluster-lib/v1.3.1` on `6d7a87c` rank higher than `v0.0.1`. With them in place, the next `flai release --pending` bumps from 1.3.1. In its scratch-clone test on TH-0014, the story's agent saw 1.3.2 planned for both components. `rabbitmq-provisioner` never had a `vX.Y.Z` release of its own, so it keeps its own numbering.
- The operator chose A on TH-0014: flai owns the version line, and release-please is retired.
- The story's agent wrote T-0026, T-0027, and T-0028 while the planner wrote T-0025 and T-0029. T-0025 duplicates T-0026, and T-0029 duplicates T-0027. TH-0015 proposes cancelling the planner's two.

Touches:

| Touch | From | Why |
|-------|------|-----|
| `scripts/seed-release-tags.sh` | layout | New script that writes the seed tags. Command sequences go in `scripts/` (`tooling.md`). `flai touches suggest` listed nothing because the story declared no touches. |
| `scripts/README.md` | layout | Indexes the scripts. |
| `Makefile` | layout | Make targets call `scripts/` (`tooling.md`). |
| `docs/contributors/index.md` | design | Its `Commits and releases` section describes release-please. |
| `CHANGELOG.md` | declared (T-0028) | The story's line goes under `## Unreleased`, which flai's release names (`git.md`). |
| `.github/workflows/release-please.yml`, `release-please-config.json`, `.release-please-manifest.json` | design (TH-0014 A.2) | Retired under A. |
| `.github/workflows/release-build.yml` | design (TH-0014 A.3) | Runs when a `kluster/v*` tag is pushed, and strips the prefix. |

Figures:

- Forecast: 2h, adjusted from flai's 2m. flai's figure is the median of four done stories times size 1, and that size counts no touches. The work is three tasks of about 30 to 45 minutes each. Delivery counts from the story's start at 19:03Z.
- Cost of delay value: not set. The story has no inputs and no epic, so the inputs were asked for on TH-0015.
- `after`: none. The story reads the output of no other story.

### Verification

- Criterion 1 was verified in a scratch clone of this repository. Running `scripts/seed-release-tags.sh` created `kluster/v1.3.1` and `kluster-lib/v1.3.1` on `6d7a87c`. A second run left them alone, and the script refused a tag already on another commit. `flai release --pending --dry-run` then planned `kluster 1.3.1 -> 1.3.2` and `kluster-lib 1.3.1 -> 1.3.2`.
- The real tags hold only once the operator runs `make seed-release-tags` in the main checkout and pushes the two tags it prints. Do this before the next `flai release --pending`, which will otherwise bump from 0.0.1. Closing release-please's PR #85 is also the operator's.
- T-0029 kept the planner's wording. The agent's duplicates, T-0026 and T-0027, were cancelled instead of the planner's T-0025 and T-0029, which TH-0015 had proposed cancelling.
