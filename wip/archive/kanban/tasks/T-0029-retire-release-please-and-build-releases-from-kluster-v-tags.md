---
id: T-0029
type: task
nature: feature
title: "Retire release-please and build releases from kluster/v* tags"
status: done
parent: S-0007
owner: alex
created: 2026-12-09T19:05:11Z
updated: 2026-12-09T19:06:06Z
transitions:
  - to: ready
    at: 2026-12-09T19:05:24Z
    by: agent-S-0007
  - to: in-progress
    at: 2026-12-09T19:05:24Z
    by: agent-S-0007
  - to: done
    at: 2026-12-09T19:06:06Z
    by: agent-S-0007
stream: S-0007
tags: [kluster]
touches: [".github/workflows/release-please.yml", release-please-config.json, ".release-please-manifest.json", ".github/workflows/release-build.yml"]
usage:
  source: log
  seconds: 42
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 12
      output: 2565
      cache_read: 669176
      cache_write: 15389
      cost: 0.3083
---
# T-0029 Retire release-please and build releases from kluster/v* tags

## Work

The operator chose A on TH-0014: flai owns the version line from now on.

- Remove `.github/workflows/release-please.yml`, `release-please-config.json`, and `.release-please-manifest.json`. Closing PR #85 is the operator's; say so in the narrative.
- Change `.github/workflows/release-build.yml` to run on a push of a `kluster/v*` tag, in place of `release: published`. Keep `workflow_dispatch`.
  - Set `VERSION` to the tag without the `kluster/` prefix, such as `v1.3.2`, and build with `-X github.com/bytepunx/kluster/cmd.Version=${VERSION}`.
  - Create the GitHub Release on the pushed tag before uploading, for example with `gh release create`, so that `install.sh`'s `releases/latest` finds it.
- Check that `install.sh` still resolves the download URL for a tag named `kluster/vX.Y.Z`. If it does not, change it, and the close widens this task's touches.

This task waits for no other task. It shares no path with T-0025, so the two run together.

## Done when

- [ ] No release-please file is left in the repository.
- [ ] `release-build.yml` triggers on `kluster/v*` tags and builds with the version stripped of its prefix. `actionlint`, if it is at hand, or a careful read, finds nothing wrong.
- [ ] `install.sh` works with the new tag name, as read or changed.
- [ ] `flai check --strict` is clean.

## Notes
