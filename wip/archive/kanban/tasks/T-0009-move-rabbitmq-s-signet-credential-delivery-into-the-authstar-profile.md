---
id: T-0009
type: task
nature: improvement
title: Move RabbitMQ's Signet credential delivery into the authstar profile
status: done
parent: S-0001
owner: alex
created: 2026-12-09T16:58:30Z
updated: 2026-12-09T18:16:30Z
transitions:
  - to: ready
    at: 2026-12-09T18:08:28Z
    by: agent-S-0001
  - to: in-progress
    at: 2026-12-09T18:08:28Z
    by: agent-S-0001
  - to: done
    at: 2026-12-09T18:16:30Z
    by: agent-S-0001
stream: S-0001
tags: [kluster-lib, rabbitmq, authstar, signet]
touches: [kluster-lib/profile/authstar.go, kluster-lib/profile/authstar_services.go, kluster-lib/profile/authstar_services_test.go]
after: [T-0008]
usage:
  source: log
  seconds: 482
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 16
      output: 4690
      cache_read: 1372696
      cache_write: 21768
      cost: 0.5263
---
# T-0009 Move RabbitMQ's Signet credential delivery into the authstar profile

## Work

Waits for T-0008, which exports the bootstrap Secret's name and keys this task reads.

In `kluster-lib/profile/authstar.go`, as the first part of the RabbitMQ provisioning step in `Configure`:

- Read the bootstrap credential from the `rabbitmq` addon's Secret and push it into Signet as RabbitMQ's own bundle, with `addon.SeedSignetSecret`, as `rabbitmq.go` did before.
- If the ADR keeps kickr, upgrade the `rabbitmq` release to the `bytepunx/rabbitmq-kickr` image with its kickr values, ConfigMap, and CSI mount, and wait for the StatefulSet to be ready again. Otherwise leave the broker as installed.
- Keep the `rabbitmq-provisioner` Job and rotate CronJob as they are.

In `kluster-lib/profile/authstar_services.go`, point `readRabbitMQAMQPURL` at the bootstrap Secret, or keep it on the connection Secret if T-0008 kept that Secret's contents, and update its comment. Cover the new reading in `authstar_services_test.go`.

## Done when

- `go test ./kluster-lib/...` passes.
- `kluster up --profile authstar` brings up all eight AuthStar services, ready, and the provisioner Job completes. Write what you ran and saw in this task's Notes, or why it could not run here.

## Notes
