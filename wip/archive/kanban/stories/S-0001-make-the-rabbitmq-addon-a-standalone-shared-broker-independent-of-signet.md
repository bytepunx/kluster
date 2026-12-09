---
id: S-0001
type: story
nature: improvement
title: Make the rabbitmq addon a standalone shared broker, independent of Signet
status: done
owner: alex
created: 2026-12-09T16:14:29Z
updated: 2026-12-09T18:59:26Z
transitions:
  - to: ready
    at: 2026-12-09T17:16:40Z
    by: alex
  - to: in-progress
    at: 2026-12-09T18:04:18Z
    by: agent-S-0001
  - to: review
    at: 2026-12-09T18:47:23Z
    by: agent-S-0001
  - to: done
    at: 2026-12-09T18:59:26Z
    by: alex
blocked:
  - from: 2026-12-09T18:31:05Z
    until: 2026-12-09T18:39:24Z
    reason: awaiting the operator on TH-0012
tags: []
topics: [rabbitmq, signet, authstar]
touches: [kluster-lib/addon/rabbitmq.go, kluster-lib/addon/rabbitmq-topology-operator.go, kluster-lib/profile/authstar.go, kluster-lib/profile/authstar_services.go, design/system/profiles-and-addons.md, docs/users/index.md, design/adrs/README.md, kluster-lib/profile/authstar_services_test.go, kluster-lib/addon/requires_test.go, scripts/cluster.sh, design/system/overview.md, design/tech/helm-charts.md, design/adrs/0009-rabbitmq-is-a-shared-broker-independent-of-signet.md, kluster-lib/addon/rabbitmq_test.go, docs/contributors/index.md, kluster-lib/addon/spire.go]
agent:
  harness: claude-code
usage:
  source: log
  seconds: 2087
  priced_by: harness
  turns:
    - day: 2026-12-09
      ceremony: 1
      test_runs: 2
      work: 63
  models:
    - model: claude-opus-5-5
      input: 230
      output: 66481
      cache_read: 19457124
      cache_write: 308553
      cost: 7.4605
  strategic:
    - kind: planner
      seconds: 57
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 7
          output: 1918
          cache_read: 348691
          cache_write: 9458
          cost: 0.1838
    - kind: orchestrator
      seconds: 65
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 67
          output: 528
          cache_read: 1892420
          cache_write: 235726
          cost: 2.0667
cost_of_delay:
  inputs:
    time_lost_per_cycle: 30m
    by: alex
    at: 2026-12-09T18:25:19Z
forecast:
  duration: 6h
  delivery: 2026-12-09T23:17:00Z
  basis: "Its own forecast of 6h; 2nd in the pull order with an in-progress limit of 2, behind S-0003."
  by: flai
  at: 2026-12-09T17:16:09Z
---
# S-0001 Make the rabbitmq addon a standalone shared broker, independent of Signet

## Goal

The `rabbitmq` addon should install a plain, shared RabbitMQ that any profile or project can use, such as AuthStar and the services that test against it. It should not depend on Signet. Today `Install` generates RabbitMQ's bootstrap credential and pushes it into Signet as RabbitMQ's own bundle, and it runs the `bytepunx/rabbitmq-kickr` image so the broker reads that credential back from Signet. So the addon only works when the `signet` addon is installed first, but `Requires()` returns nil. It works today only because the `authstar` profile requires `signet` (see design/system/profiles-and-addons.md, `rabbitmq`).

## Acceptance criteria
- [x] The `rabbitmq` addon installs and passes `Ready` on a cluster without Signet, for example `kluster up --profile spire --addon rabbitmq`, with no call to Signet.
- [x] RabbitMQ runs in its own shared namespace, and its bootstrap credential lives in a Kubernetes Secret there that other profiles and projects can read.
- [x] Delivering RabbitMQ credentials through Signet (kickr, the bundle push, the provisioner Job) is done by the `authstar` profile, or a step that declares its dependency on `signet`, and not by the `rabbitmq` addon.
- [x] Every addon's `Requires()` names each addon it actually calls, and a test fails when an addon's install uses Signet without requiring `signet`.
- [x] `kluster up --profile authstar` still brings up all eight AuthStar services, ready, and `make cluster` passes.
- [x] design/system/profiles-and-addons.md, docs/users/index.md, and design/tech say how it works now, and an ADR records the decision.

## Tasks
- T-0007 Record the decision that RabbitMQ is a shared broker independent of Signet
- T-0008 Make the rabbitmq addon install a plain broker with its credential in a Secret
- T-0009 Move RabbitMQ's Signet credential delivery into the authstar profile
- T-0010 Test that every addon requires each addon its install calls
- T-0011 Prove the standalone broker in the cluster test
- T-0012 Document the standalone RabbitMQ broker and where Signet delivery moved

## Notes

Found during the flai import review on 2026-12-09. Related: the provisioner image writes per-service credentials to the wrong Signet path, which is why the five AuthStar services share the bootstrap credential (profile/authstar_services.go, readRabbitMQAMQPURL).

### Planning

Touches, by source:

| Touch | Source |
|-------|--------|
| `kluster-lib/addon/rabbitmq.go`, `kluster-lib/addon/rabbitmq-topology-operator.go`, `kluster-lib/profile/authstar.go`, `kluster-lib/profile/authstar_services.go`, `design/system/profiles-and-addons.md`, `docs/users/index.md` | declared |
| `design/adrs/0008-rabbitmq-is-a-shared-broker-independent-of-signet.md`, `design/adrs/README.md` | criteria: an ADR records the decision; 0008 is the next free number today |
| `kluster-lib/addon/requires_test.go` | criteria: a test of every addon's `Requires()`; a new file in the addon package |
| `kluster-lib/profile/authstar_services_test.go` | layout: tests `readRabbitMQAMQPURL`'s package |
| `scripts/cluster.sh` | criteria: `make cluster` runs it; it gains the standalone broker check |
| `design/system/overview.md`, `design/tech/helm-charts.md` | design: both describe `rabbitmq-kickr` and the RabbitMQ image |

From `flai touches suggest`, `kluster/cmd/up.go` (62%) and the root documents co-changed with the declared files during the import, not for this change: left out, since the CLI's flags do not change. `kluster-lib/addon/signet.go` and `signet_admin.go` (38%) are left out: the Signet helpers are called from a new place, not changed. No folder touches.

Forecast: 6h, against flai's 1h default, which rests on no done story. Six tasks in four layers, and two need live clusters, one of them the full `authstar` profile, which takes many minutes per attempt. Delivery assumes the story is pulled once a lane frees and accepted within a day.

Cost of delay: no value yet. The story has no inputs and no epic; asked on TH-0004.

No `after`: the story reads nothing another open story writes. S-0002 and S-0003 change `kluster-lib` too, which a trial merge judges.
