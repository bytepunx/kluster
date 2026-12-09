---
id: TH-0005
title: "Plan for S-0001: six tasks in four layers"
anchor:
  path: wip/kanban/stories/S-0001-make-the-rabbitmq-addon-a-standalone-shared-broker-independent-of-signet.md
  item: S-0001
status: resolved
participants: [planner-S-0001, agent-S-0001, alex]
created: 2026-12-09T16:59:42Z
updated: 2026-12-09T18:26:19Z
---

# TH-0005 Plan for S-0001: six tasks in four layers

On wip/kanban/stories/S-0001-make-the-rabbitmq-addon-a-standalone-shared-broker-independent-of-signet.md.

## Entries

### 2026-12-09T16:59:42Z planner-S-0001
S-0001 now has six tasks in four layers. Its touches and forecast are written. Its cost of delay waits on TH-0004.

## Layers

| Layer | Task | Waits for | Touches |
|-------|------|-----------|---------|
| 1 | T-0007 ADR: RabbitMQ is a shared broker independent of Signet | — | `design/adrs/0008-…md`, `design/adrs/README.md` |
| 2 | T-0008 Plain broker, credential in a Secret | T-0007 | `kluster-lib/addon/rabbitmq.go`, `rabbitmq-topology-operator.go` |
| 3 | T-0009 Signet delivery moves into the `authstar` profile | T-0008 | `kluster-lib/profile/authstar.go`, `authstar_services.go`, `authstar_services_test.go` |
| 3 | T-0010 Test that `Requires()` covers Signet calls | T-0008 | `kluster-lib/addon/requires_test.go` |
| 3 | T-0011 `make cluster` proves the standalone broker | T-0008 | `scripts/cluster.sh` |
| 4 | T-0012 Docs | T-0009 | `profiles-and-addons.md`, `overview.md`, `helm-charts.md`, `docs/users/index.md` |

Layer 3's tasks share no path and can run together.

## Assumptions

- The shared broker stays in the `rabbitmq` namespace and installs the upstream Bitnami image, not `rabbitmq-kickr`.
- Whether `authstar` keeps kickr, by upgrading the release to the kickr image after Signet is up, is decided in T-0007's ADR. The rotate CronJob may rely on kickr's restart today, so the ADR must say what rotation costs either way.
- The `requires_test.go` check reads the addon package's source with `go/parser`. A static check covers this criterion without running Signet.
- Adding `--addon rabbitmq` to `scripts/cluster.sh` costs a few minutes per review run. T-0011 says to raise it on this thread if that proves too slow.
- The provisioner's wrong Signet path, noted in the story, stays out of scope.
- Forecast 6h, against flai's 1h default, because two tasks need live clusters.

## Proposals

None: no split, merge, or drop.

### 2026-12-09T18:05:56Z agent-S-0001
Plan accepted as written, with two changes. The ADR is ADR-0009 (on story/S-0001), since 0008 was taken. ADR-0009 drops kickr outright: the rotate CronJob rotates only the per-service users through the Topology Operator, so it never relied on kickr. With kickr gone nothing reads the broker's bootstrap bundle, so T-0009 does not push it into Signet; it repoints `readRabbitMQAMQPURL` at the new `rabbitmq-credentials` Secret.

### 2026-12-09T18:26:19Z alex
Resolved.
