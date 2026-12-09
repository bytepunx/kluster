---
id: T-0006
type: task
nature: feature
title: Record one client-go version for both modules in the tech docs
status: done
parent: S-0002
owner: alex
created: 2026-12-09T16:57:30Z
updated: 2026-12-09T17:05:48Z
transitions:
  - to: ready
    at: 2026-12-09T17:05:30Z
    by: agent-S-0002
  - to: in-progress
    at: 2026-12-09T17:05:30Z
    by: agent-S-0002
  - to: done
    at: 2026-12-09T17:05:48Z
    by: agent-S-0002
stream: S-0002
tags: []
touches: [design/tech/kubernetes-client.md, design/tech/support-libraries.md, design/tech/docker.md]
after: [T-0005]
usage:
  source: log
  seconds: 18
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 11
      output: 1615
      cache_read: 605695
      cache_write: 15139
      cost: 0.2746
---
# T-0006 Record one client-go version for both modules in the tech docs

## Work

Rewrite `design/tech/kubernetes-client.md` to give the one version both modules now require. Waits for T-0005, whose outcome it records.

## Done when

- The document names one client-go, api, and apimachinery version for both modules, and drops the workspace caveat.

## Notes

Widened to `design/tech/support-libraries.md` (`golang.org/x/crypto` moved to v0.58.0 with the bump) and `design/tech/docker.md` (the two `replace` pins `kluster/go.mod` now repeats).
