---
id: ADR-0010
title: "flai release owns kluster's version line, continuing release-please's v1 tags as kluster/vX.Y.Z"
status: accepted
date: 2026-12-09
supersedes: []
superseded_by: [ADR-0011]
---

# ADR-0010 flai release owns kluster's version line, continuing release-please's v1 tags as kluster/vX.Y.Z

## Context

Before the project came under system-flow, release-please cut root tags from `v1.0.0` to `v1.3.1`. Each one made a GitHub Release, and `release-build.yml` attached the CLI binaries that `install.sh` downloads. flai's `release --pending` tags each component as `<name>/vX.Y.Z` and bases each version on the highest such tag. It found none, so its first publish pushed `kluster/v0.0.1` and `kluster-lib/v0.0.1`. Meanwhile release-please opened PR #85 for `v1.4.0`, so two tools were cutting competing versions.

## Decision

flai owns the version line (operator's answer on TH-0014).

- `scripts/seed-release-tags.sh` (`make seed-release-tags`) tags `kluster/v1.3.1` and `kluster-lib/v1.3.1` on the commit `v1.3.1` names. flai's next publish increments from 1.3.1. The stray `*/v0.0.1` tags stay, and flai passes over them because 1.3.1 is higher.
- release-please is removed: its workflow, `release-please-config.json`, and `.release-please-manifest.json`.
- `release-build.yml` runs when a `kluster/v*` tag is pushed. It creates the GitHub Release, marked latest, and builds with the version stripped of its prefix, such as `v1.3.2`. `kluster-lib` tags make no GitHub Release.

## Consequences

- One version line. Releases are published by `flai release --pending`, never by merging a release pull request.
- The GitHub Release tag names change from `vX.Y.Z` to `kluster/vX.Y.Z`. `install.sh` reads the tag from `releases/latest` and uses it as is.
- `CHANGELOG.md` gets no generated entries from release-please any more. Stories write their lines under `## Unreleased`, as `design/conventions/git.md` says.
