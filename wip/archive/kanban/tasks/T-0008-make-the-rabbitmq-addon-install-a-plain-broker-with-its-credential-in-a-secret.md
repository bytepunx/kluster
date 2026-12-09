---
id: T-0008
type: task
nature: improvement
title: Make the rabbitmq addon install a plain broker with its credential in a Secret
status: done
parent: S-0001
owner: alex
created: 2026-12-09T16:58:24Z
updated: 2026-12-09T18:07:54Z
transitions:
  - to: ready
    at: 2026-12-09T18:05:58Z
    by: agent-S-0001
  - to: in-progress
    at: 2026-12-09T18:05:58Z
    by: agent-S-0001
  - to: done
    at: 2026-12-09T18:07:54Z
    by: agent-S-0001
stream: S-0001
tags: [kluster-lib, rabbitmq]
touches: [kluster-lib/addon/rabbitmq.go, kluster-lib/addon/rabbitmq-topology-operator.go, kluster-lib/profile/spire.go, kluster-lib/addon/rabbitmq_test.go]
after: [T-0007]
usage:
  source: log
  seconds: 116
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 26
      output: 7373
      cache_read: 2157866
      cache_write: 34220
      cost: 0.8274
---
# T-0008 Make the rabbitmq addon install a plain broker with its credential in a Secret

## Work

Waits for T-0007, whose ADR names the image, the namespace, and the Secret this task implements.

In `kluster-lib/addon/rabbitmq.go`:

- Drop the kickr ConfigMap, the kickr environment variables and volumes, the SPIFFE CSI mount, and `seedRabbitMQBootstrapCredential`'s calls to `SeedSignetSecret`.
- Install the upstream Bitnami RabbitMQ image the chart resolves (keeping `bitnamilegacy` and `allowInsecureImages` only if the chart still needs them).
- Generate the bootstrap username and password, and write them to the Secret the ADR names, in the `rabbitmq` namespace. Export its name and keys for the `authstar` profile.
- Keep the `rabbitmq-topology-operator-connection` Secret working. Move its creation to `rabbitmq-topology-operator.go` if the ADR says the operator owns it, reading the credential from the new Secret.
- `Requires()` stays nil, now truthfully.

## Done when

- `rabbitmq.go` calls nothing in Signet and imports nothing Signet-specific.
- `go build ./...` and `go test ./kluster-lib/...` pass.
- `kluster up --profile spire --addon rabbitmq` on a k3d cluster installs RabbitMQ, `Ready` passes, and the bootstrap Secret holds a credential that logs in to the management API. Write what you ran and saw in this task's Notes.

## Notes
