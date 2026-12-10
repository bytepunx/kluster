---
id: T-0034
type: task
nature: remediation
title: Make the authstar profile's Configure safe to run again after a failed run
status: done
parent: S-0009
owner: alex
created: 2026-12-10T20:24:10Z
updated: 2026-12-10T20:48:33Z
transitions:
  - to: ready
    at: 2026-12-10T20:36:18Z
    by: agent-S-0009
  - to: in-progress
    at: 2026-12-10T20:36:18Z
    by: agent-S-0009
  - to: done
    at: 2026-12-10T20:48:33Z
    by: agent-S-0009
stream: S-0009
tags: [kluster-lib]
touches: [kluster-lib/profile/authstar.go, kluster-lib/profile/authstar_services.go, kluster-lib/profile/authstar_services_test.go]
usage:
  source: log
  seconds: 735
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 11
      output: 7124
      cache_read: 926801
      cache_write: 38809
      cost: 0.6087
---
# T-0034 Make the authstar profile's Configure safe to run again after a failed run

## Work

A resumed `kluster up` runs `Configure` again on what the first run left. Two things in `kluster-lib/profile` break that:

- Failed Jobs. `waitForJobComplete` returns an error at once when the Job has a Failed condition, and applying the same manifest again does not restart it. So a `rabbitmq-provisioner-bootstrap` or `authstar-db-init` Job that failed the first time fails every resume. Before applying each, delete a Job of that name that failed, with its pods, and wait until it is gone. Leave a running or complete one.
- Seeded secrets. `seedAuthStarBundles` makes new operator tokens, peppers, and keys on each run, and `writeAuthStarTokens` writes the new tokens to the host. Services already running from the first run may hold the old values. Make the running services end on the values of the last run, for example with a pod template annotation that changes with the seed so the Deployments roll.

No `after`: this is the first layer, and it shares no path with the addon task.

## Done when

- A test with client-go's fake client shows a failed Job is deleted before the apply, and a complete or running one is kept.
- A test shows the Deployment manifests of the services that read a seeded bundle change when the seed does.
- `go test ./kluster-lib/profile/...` passes.

## Notes
