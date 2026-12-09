---
id: T-0001
type: task
nature: remediation
title: Pin spire and spire-crds from the hardened chart repository in the version catalog
status: done
parent: S-0003
owner: alex
created: 2026-12-09T16:35:48Z
updated: 2026-12-09T17:24:55Z
transitions:
  - to: ready
    at: 2026-12-09T17:16:29Z
    by: agent-S-0003
  - to: in-progress
    at: 2026-12-09T17:16:29Z
    by: agent-S-0003
  - to: done
    at: 2026-12-09T17:24:55Z
    by: agent-S-0003
stream: S-0003
tags: [kluster-lib]
touches: [kluster-lib/versions/versions.go, kluster-lib/versions/versions_test.go]
usage:
  source: log
  seconds: 506
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 12
      output: 2957
      cache_read: 854178
      cache_write: 19330
      cost: 0.3574
---
# T-0001 Pin spire and spire-crds from the hardened chart repository in the version catalog

## Work

In `kluster-lib/versions/versions.go`, point the `spire` entry of `Catalog` at `https://spiffe.github.io/helm-charts-hardened` and add a `spire-crds` entry from the same repository, listed before `spire`, so that `Fetch` resolves both from one `index.yaml` and `kluster charts list` shows both.

`chart-versions.yaml` stores only addon names and versions. A file written before this change pins `spire: 0.13.0` and has no `spire-crds`. When `Ensure` loads a file that lacks a `Catalog` entry, print a warning that names `kluster charts update`, so the user knows to refetch.

Add `kluster-lib/versions/versions_test.go`: the catalog holds both entries from the hardened repository; `latestStable` picks the newest stable chart from a fixture index; a loaded file missing `spire-crds` triggers the warning.

Waits for nothing: it is in the first layer with the `spire` addon task, and the two share no path.

## Done when

- `Catalog` holds `spire-crds` and `spire` from `https://spiffe.github.io/helm-charts-hardened`, `spire-crds` first.
- A fresh `kluster charts update` resolves `spire` to 0.31.1 or later, as of 2026-12-09.
- A pin file without `spire-crds` gives a warning naming `kluster charts update`.
- `kluster-lib/versions/versions_test.go` covers the three cases above and `flai test` passes on `kluster-lib/versions/`.

## Notes

The live hardened index on 2026-12-09 has `spire` 0.31.1 and `spire-crds` 0.6.1 as newest stable. The warning covers any `Catalog` entry a pin file lacks; a pre-change file always lacks `spire-crds`, so it always fires for one.
