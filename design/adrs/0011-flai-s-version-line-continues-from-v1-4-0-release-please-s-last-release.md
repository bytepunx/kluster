---
id: ADR-0011
title: "flai's version line continues from v1.4.0, release-please's last release"
status: accepted
date: 2026-12-09
supersedes: [ADR-0010]
superseded_by: []
---

# ADR-0011 flai's version line continues from v1.4.0, release-please's last release

## Context

ADR-0010 seeded flai's tag line at `kluster/v1.3.1` and `kluster-lib/v1.3.1`, release-please's last release when S-0007 was written. Before S-0007 reached `main`, release-please's PR #85 merged and published `v1.4.0`, and `release-build.yml` attached its binaries. The v1.3.1 seed tags were never pushed. Seeded at 1.3.1, flai's next minor release would have been `kluster/v1.4.0`, a second 1.4.0 with different contents from the one users already have.

## Decision

flai's version line continues from `v1.4.0`, release-please's last release. `kluster/v1.4.0` and `kluster-lib/v1.4.0` are annotated tags on the commit `v1.4.0` names (`5879acd`), and they are pushed. `scripts/seed-release-tags.sh` defaults to `v1.4.0`. Everything else in ADR-0010 stands: flai owns the line, release-please is removed, and a pushed `kluster/v*` tag runs `release-build.yml`.

## Consequences

- flai's next publish bumps from 1.4.0, so the first flai-cut release is `kluster/v1.4.1` or `kluster/v1.5.0`. No version is cut twice.
- Pushing the seed tags made no GitHub Release: the workflow at the `v1.4.0` commit still runs on a published release, not on a tag push. `v1.4.0` stays the latest release until flai publishes.
- `v1.4.0` is the last release whose tag has no `kluster/` prefix.

## Alternatives considered

- Keep the v1.3.1 seed: flai would cut a second, different 1.4.0.
- Seed at v1.3.1 and delete the v1.4.0 release: it withdraws binaries already published, for no gain.
