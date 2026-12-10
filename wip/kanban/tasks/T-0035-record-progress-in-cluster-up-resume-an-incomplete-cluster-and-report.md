---
id: T-0035
type: task
nature: feature
title: Record progress in cluster.Up, resume an incomplete cluster, and report completeness in Status
status: done
parent: S-0009
owner: alex
created: 2026-12-10T20:24:22Z
updated: 2026-12-10T20:52:03Z
transitions:
  - to: ready
    at: 2026-12-10T20:50:56Z
    by: agent-S-0009
  - to: in-progress
    at: 2026-12-10T20:50:56Z
    by: agent-S-0009
  - to: done
    at: 2026-12-10T20:52:03Z
    by: agent-S-0009
stream: S-0009
tags: [kluster-lib]
touches: [kluster-lib/cluster/cluster.go, kluster-lib/cluster/cluster_test.go, kluster-lib/cluster/lock.go, kluster-lib/cluster/state.go]
after: [T-0032, T-0033]
usage:
  source: log
  seconds: 67
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 3
      output: 1773
      cache_read: 230667
      cache_write: 9659
      cost: 0.1515
---
# T-0035 Record progress in cluster.Up, resume an incomplete cluster, and report completeness in Status

## Work

Waits for T-0032, whose marker it writes and reads, and T-0033, whose release clean-up the resume calls.

In `kluster-lib/cluster/cluster.go`:

- Record. `Up` writes the marker right after the cluster is created, then updates it after each addon's `Install`, each addon's `Ready`, and each profile's `Configure`.
- Resume. Before `Create`, `Up` looks for the cluster in `provider.List`. If it exists:
  - not running: refuse, saying so;
  - no marker, or a complete one: refuse as today, with "already exists";
  - an incomplete one: if the requested profiles, addons, trust domain, or Postgres preset differ from the recorded ones, refuse and print the command that matches the record, such as `kluster up --profile authstar --name x`. The CLI's default profile is `spire`, so a bare `kluster up --name x` must not change what an authstar cluster becomes. Otherwise clear pending Helm releases and continue.
- On a resume, an addon recorded as installed and Ready is not touched. One installed but not Ready is only waited for. Any other is installed, then waited for. Then `Configure` runs for each profile not recorded as configured. Addons go in dependency order.
- Guidance. The failure text names both ways out: run `kluster up` again with the same settings to finish the cluster, or `kluster down`.
- Status. It returns, per cluster, complete, incomplete, or unknown (no marker, not running, or not reachable), the missing addons, and whether `Configure` ran. For an addon installed but not recorded Ready, ask its `Ready` under a short deadline, a few seconds for the whole cluster, since `Ready` polls for up to 10 minutes. One unreachable cluster must not fail the listing.

`Up` builds its clients through `addon.NewClusterHandle`; give `Cluster` a replaceable function for that so tests pass a handle with client-go's fake client. The fake provider in `cluster_test.go` must list the cluster it created. `Up` also calls `versions.Ensure`, so a test sets `XDG_CONFIG_HOME` to a folder with a pin file and needs no network.

## Done when

Tests in `cluster_test.go`, with no real cluster, cover:

- an `Up` whose second addon fails leaves `Status` incomplete with that addon named missing, and the error names both ways out;
- a process that stops partway, simulated by a marker with one addon done, reads the same;
- a second `Up` installs only the missing addons, in order, runs `Configure`, and leaves the cluster complete; the first addon's `Install` ran once;
- an `Up` where only `Configure` failed runs `Configure` alone;
- an `Up` on a complete cluster, and on one with no marker, refuses and changes nothing;
- an `Up` with another profile on an incomplete cluster refuses and names the recorded one.

`go test ./kluster-lib/...` passes.

## Notes
