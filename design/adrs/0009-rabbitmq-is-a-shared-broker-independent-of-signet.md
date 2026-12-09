---
id: ADR-0009
title: RabbitMQ is a shared broker independent of Signet
status: accepted
date: 2026-12-09
supersedes: []
superseded_by: []
refines: [ADR-0004]
---

# ADR-0009 RabbitMQ is a shared broker independent of Signet

## Context

The `rabbitmq` addon generated RabbitMQ's bootstrap credential, pushed it into Signet as RabbitMQ's own bundle, and ran the `bytepunx/rabbitmq-kickr` image so the broker read it back from Signet at start. So the addon worked only when the `signet` addon was installed first, yet its `Requires()` returned nil. It worked only because the `authstar` profile requires `signet`. A project that wants just a broker, such as AuthStar's services testing against one, had to install SPIRE and Signet too, and `--addon rabbitmq` on any other profile failed.

kickr gave the broker nothing it did not already have. The same credential was baked into the chart's `auth.username` and `auth.password`, because first boot needs it there. The `rabbitmq-provisioner` rotate CronJob rotates the per-service users (`tower`, `keep`) through the Topology Operator's `User` resources and pushes them into those services' own bundles; it never rotates the broker's bootstrap credential, so it relies on no kickr restart.

## Decision

The `rabbitmq` addon installs a plain, shared RabbitMQ whose bootstrap credential lives in a Kubernetes Secret, and calls nothing in Signet.

- It runs the Bitnami RabbitMQ image from the free `bitnamilegacy` organisation (the pinned tag is no longer served from `bitnami`), with no kickr, no kickr ConfigMap, and no SPIFFE CSI mount, in the `rabbitmq` namespace.
- `Install` generates the bootstrap credential and keeps it in the Secret `rabbitmq-credentials` in that namespace, with the keys `username`, `password`, `host`, `amqp-uri`, and `management-uri`. Other profiles and projects read that Secret. Its `Requires()` stays empty, now truthfully.
- The `rabbitmq-topology-operator` addon, which requires `rabbitmq`, creates its own `rabbitmq-topology-operator-connection` Secret from `rabbitmq-credentials`.
- Delivering RabbitMQ credentials through Signet belongs to the `authstar` profile, which requires `signet`: its `Configure` runs the `rabbitmq-provisioner` Job and its rotate CronJob, and seeds the AuthStar services' bundles. No profile runs kickr, and nothing pushes the broker's bootstrap credential into Signet, since nothing read it but kickr.
- Every addon's `Requires()` names each addon its code calls into. A test in `kluster-lib/addon` fails when an addon uses Signet without requiring `signet`.

This refines [ADR-0004](0004-profiles-compose-addons-installed-in-topological-order.md): an addon's declared prerequisites are checked by a test, not only by convention.

## Consequences

- `kluster up --profile spire --addon rabbitmq`, or `--addon rabbitmq` on any profile, gives a working broker with no Signet.
- The broker's bootstrap credential is a plain Kubernetes Secret, readable by anyone with RBAC on the `rabbitmq` namespace. That is acceptable on a disposable local cluster ([security.md](../system/security.md)).
- AuthStar's local cluster no longer exercises kickr. kluster still builds the `bytepunx/rabbitmq-kickr` image from `images/rabbitmq-kickr/`, though no profile runs it; removing it, or using it again, is a separate change.
- The `rabbitmq` namespace stays registered with SPIRE, because the provisioner Job there still needs an SVID to reach Signet.

## Alternatives considered

- Keep kickr by having the `authstar` profile upgrade the release to the kickr image after Signet is up: a second rollout of the broker on every `kluster up` for a credential that never rotates.
- Declare `signet` in the `rabbitmq` addon's `Requires()`: truthful, but keeps the broker unusable without SPIRE and Signet.
- Move the bootstrap push into the `authstar` profile: nothing reads that bundle once kickr is gone, so it would be dead configuration.
