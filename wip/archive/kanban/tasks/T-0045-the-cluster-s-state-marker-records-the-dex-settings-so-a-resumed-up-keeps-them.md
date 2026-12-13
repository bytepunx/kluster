---
id: T-0045
type: task
nature: feature
title: The cluster's state marker records the Dex settings, so a resumed up keeps them
status: done
parent: S-0012
owner: alex
created: 2026-12-13T10:40:49Z
updated: 2026-12-13T11:10:05Z
transitions:
  - to: ready
    at: 2026-12-13T11:08:13Z
    by: agent-S-0012
  - to: in-progress
    at: 2026-12-13T11:08:13Z
    by: agent-S-0012
  - to: done
    at: 2026-12-13T11:10:05Z
    by: agent-S-0012
stream: S-0012
tags: [kluster-lib, dex]
touches: [kluster-lib/cluster/state.go, kluster-lib/cluster/state_test.go]
after: [T-0044]
usage:
  source: log
  seconds: 112
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 13
      output: 3797
      cache_read: 811504
      cache_write: 16123
      cost: 0.357
---
# T-0045 The cluster's state marker records the Dex settings, so a resumed up keeps them

## Work

Waits for T-0044, whose Dex block in `provider.ClusterConfig` it records.

- Add the Dex settings to `StateConfig` in `kluster-lib/cluster/state.go`, so a cluster made with them and left incomplete is finished with them, and `equal` treats a changed redirect URI or user as other settings.
- Keep the comparison stable across runs: a password hashed again gets a new salt, so record and compare what the file says (the password or the hash as given), not a fresh hash.
- Make `upCommand`'s message say that the Dex settings come from `kluster.yaml`, since no flag carries them.
- Cover in `kluster-lib/cluster/state_test.go`: equal settings with Dex users and URIs, a changed URI, a changed user, and a state written before this change, with no Dex block, which still reads and compares equal to a config with no Dex settings.

## Done when

- `go test ./...` in `kluster-lib` passes, with the new cases in `kluster-lib/cluster/state_test.go`.
- A state marker written by the previous kluster reads without error and matches a config with no Dex settings.

## Notes
