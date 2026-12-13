---
id: T-0048
type: task
nature: feature
title: The cluster tier proves Dex takes kluster.yaml's redirect URIs and static users on a live cluster
status: done
parent: S-0012
owner: alex
created: 2026-12-13T11:19:06Z
updated: 2026-12-13T11:31:46Z
transitions:
  - to: ready
    at: 2026-12-13T11:19:15Z
    by: agent-S-0012
  - to: in-progress
    at: 2026-12-13T11:19:15Z
    by: agent-S-0012
  - to: done
    at: 2026-12-13T11:31:46Z
    by: agent-S-0012
stream: S-0012
tags: []
touches: [scripts/cluster.sh]
usage:
  source: log
  seconds: 751
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 28
      output: 8256
      cache_read: 1764472
      cache_write: 35056
      cost: 0.7761
---

# T-0048 The cluster tier proves Dex takes kluster.yaml's redirect URIs and static users on a live cluster

## Work

Waits for nothing: T-0044 to T-0047 are done. Added after review, when the operator sent S-0012 back on TH-0026: criteria 1 and 2 need a live cluster.

- In `scripts/cluster.sh`, give the second cluster (spire with rabbitmq) the `dex` addon and a `kluster.yaml`, passed with `--config`, whose `dex:` block adds one redirect URI and two users, one by password and one by hash.
- After it is complete, read Dex's config from Secret `dex/dex` and check it holds the added URI and both users.
- Sign in through Dex's authorization-code flow from a pod in the cluster, as the added users and the default user, with the added redirect URI, and check Dex redirects to it with a code. A wrong password must not.
- The killed first run and the second run that finishes it use the same file, which covers a resumed up keeping the settings (criterion 4).

## Done when

- `flai test cluster` passes with the new checks.

## Notes
