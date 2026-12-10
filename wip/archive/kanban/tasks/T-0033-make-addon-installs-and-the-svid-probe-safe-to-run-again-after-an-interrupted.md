---
id: T-0033
type: task
nature: remediation
title: Make addon installs and the SVID probe safe to run again after an interrupted run
status: done
parent: S-0009
owner: alex
created: 2026-12-10T20:24:06Z
updated: 2026-12-10T20:48:32Z
transitions:
  - to: ready
    at: 2026-12-10T20:36:18Z
    by: agent-S-0009
  - to: in-progress
    at: 2026-12-10T20:36:18Z
    by: agent-S-0009
  - to: done
    at: 2026-12-10T20:48:32Z
    by: agent-S-0009
stream: S-0009
tags: [kluster-lib]
touches: [kluster-lib/addon/release.go, kluster-lib/addon/release_test.go, kluster-lib/addon/probe.go, kluster-lib/addon/signet.go]
usage:
  source: log
  seconds: 734
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 11
      output: 5671
      cache_read: 1202036
      cache_write: 29866
      cost: 0.5723
---
# T-0033 Make addon installs and the SVID probe safe to run again after an interrupted run

## Work

A process killed mid-install leaves things a second run trips over. Fix these in `kluster-lib/addon`:

- Pending Helm release. Helm refuses to upgrade a release in a pending state (`prepareUpgrade` returns `errPending`), and `InstallOrUpgradeChart` takes the upgrade path for any release that exists. In a new `release.go`, add an exported function that clears the release records left pending in the cluster. Helm keeps them as Secrets labelled `owner=helm` and `status`; find them by label in every namespace. Removing the record of a first install lets Helm install again over resources it labelled. It must leave deployed and failed releases alone.
- Probe pod. `ProbeSVID` deletes its pod in a `defer`, so a killed run leaves it and the next `Create` fails with AlreadyExists. Delete a leftover pod, and wait until it is gone, before creating.
- Signet's audit chain key. `SignetAddon.Install` makes a new one each run. Check whether a new key under a signetd that already started breaks its audit chain. If it does, reuse the existing release's key; if it does not, say so in a comment.

Read every other addon's `Install` for the same class of fault and fix what you find, widening the touches. `rabbitmq` regenerates its credential and rewrites its Secret with it, which is consistent, since its broker keeps no data.

No `after`: this is the first layer.

## Done when

- `release_test.go`, with client-go's fake client, shows a pending release's record is removed and deployed and failed ones are kept.
- `go test ./kluster-lib/addon/...` passes.
- `ProbeSVID` no longer fails because its pod exists.

## Notes
