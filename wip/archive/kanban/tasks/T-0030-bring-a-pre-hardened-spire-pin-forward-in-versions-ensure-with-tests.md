---
id: T-0030
type: task
nature: remediation
title: Bring a pre-hardened spire pin forward in versions.Ensure, with tests
status: done
parent: S-0008
owner: alex
created: 2026-12-10T02:34:21Z
updated: 2026-12-10T20:22:20Z
transitions:
  - to: ready
    at: 2026-12-10T20:21:49Z
    by: agent-S-0008
  - to: in-progress
    at: 2026-12-10T20:21:49Z
    by: agent-S-0008
  - to: done
    at: 2026-12-10T20:22:20Z
    by: agent-S-0008
stream: S-0008
tags: [kluster-lib]
touches: [kluster-lib/versions/versions.go, kluster-lib/versions/versions_test.go]
usage:
  source: log
  seconds: 31
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2
      output: 700
      cache_read: 105741
      cache_write: 11156
      cost: 0.1244
---
# T-0030 Bring a pre-hardened spire pin forward in versions.Ensure, with tests

## Work

In `kluster-lib/versions/versions.go`, give the package the oldest hardened `spire` chart the addon's values and readiness check support (0.31.1, the version `spireValues` in `kluster-lib/addon/spire.go` is written against) and the `spire-crds` version that goes with it (0.6.1), as constants.

Add a check, such as `Stale(f File)`, that reports a pin file as stale for SPIRE when its `spire` pin is below that floor by semver, or when it pins no `spire-crds`. In `Ensure`, when a loaded file is stale, set `spire` and `spire-crds` to the hardened versions, leave every other pin as it was, save the file, and print to stderr which pins changed, from what to what, and the file's path. A `spire` pin that does not parse as semver is treated as stale too. A pin file with `spire` at or above the floor and `spire-crds` present is left alone.

This brings the file forward rather than refusing it, as the plan's thread on S-0008 says. If that answer changes to refusing, `Ensure` returns an error naming the pin file, the stale `spire` version, and `kluster charts update` instead, and `cluster.Up` already stops on it before creating the cluster.

In `kluster-lib/versions/versions_test.go`, replace `TestEnsureWarnsWhenPinFileLacksCatalogEntry` with tests that need no cluster and no network:

- `oldPinFile()` through `Ensure`: `For("spire")` is 0.31.1, `For("spire-crds")` is 0.6.1, the saved file says the same, and stderr names both changes.
- `spire` 0.13.0 with `spire-crds` present: brought forward all the same.
- A file at the floor with `spire-crds`: unchanged, nothing printed.
- Every other addon's pin in the file is unchanged after `Ensure`.

No `after`: this is the first layer.

## Done when

- `go test ./kluster-lib/versions/...` passes with the tests above.
- `Ensure` on the `oldPinFile` fixture never leaves `spire` below 0.31.1 or `spire-crds` unpinned, and leaves other pins untouched.

## Notes
