---
id: S-0001
type: story
nature: improvement
title: Make the rabbitmq addon a standalone shared broker, independent of Signet
status: backlog
owner: alex
created: 2026-12-09T16:14:29Z
updated: 2026-12-09T16:14:29Z
transitions: []
tags: []
topics: [rabbitmq, signet, authstar]
touches: [kluster-lib/addon/rabbitmq.go, kluster-lib/addon/rabbitmq-topology-operator.go, kluster-lib/profile/authstar.go, kluster-lib/profile/authstar_services.go, design/system/profiles-and-addons.md, docs/users/index.md]
agent:
  harness: claude-code
---
# S-0001 Make the rabbitmq addon a standalone shared broker, independent of Signet

## Goal

The `rabbitmq` addon should install a plain, shared RabbitMQ that any profile or project can use, such as AuthStar and the services that test against it. It should not depend on Signet. Today `Install` generates RabbitMQ's bootstrap credential and pushes it into Signet as RabbitMQ's own bundle, and it runs the `bytepunx/rabbitmq-kickr` image so the broker reads that credential back from Signet. So the addon only works when the `signet` addon is installed first, but `Requires()` returns nil. It works today only because the `authstar` profile requires `signet` (see design/system/profiles-and-addons.md, `rabbitmq`).

## Acceptance criteria
- [ ] The `rabbitmq` addon installs and passes `Ready` on a cluster without Signet, for example `kluster up --profile spire --addon rabbitmq`, with no call to Signet.
- [ ] RabbitMQ runs in its own shared namespace, and its bootstrap credential lives in a Kubernetes Secret there that other profiles and projects can read.
- [ ] Delivering RabbitMQ credentials through Signet (kickr, the bundle push, the provisioner Job) is done by the `authstar` profile, or a step that declares its dependency on `signet`, and not by the `rabbitmq` addon.
- [ ] Every addon's `Requires()` names each addon it actually calls, and a test fails when an addon's install uses Signet without requiring `signet`.
- [ ] `kluster up --profile authstar` still brings up all eight AuthStar services, ready, and `make cluster` passes.
- [ ] design/system/profiles-and-addons.md, docs/users/index.md, and design/tech say how it works now, and an ADR records the decision.

## Tasks

## Notes

Found during the flai import review on 2026-12-09. Related: the provisioner image writes per-service credentials to the wrong Signet path, which is why the five AuthStar services share the bootstrap credential (profile/authstar_services.go, readRabbitMQAMQPURL).
