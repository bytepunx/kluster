---
id: T-0012
type: task
nature: improvement
title: Document the standalone RabbitMQ broker and where Signet delivery moved
status: done
parent: S-0001
owner: alex
created: 2026-12-09T16:58:45Z
updated: 2026-12-09T18:18:40Z
transitions:
  - to: ready
    at: 2026-12-09T18:17:20Z
    by: agent-S-0001
  - to: in-progress
    at: 2026-12-09T18:17:20Z
    by: agent-S-0001
  - to: done
    at: 2026-12-09T18:18:40Z
    by: agent-S-0001
stream: S-0001
tags: [docs, rabbitmq]
touches: [design/system/profiles-and-addons.md, design/system/overview.md, design/tech/helm-charts.md, docs/users/index.md, kluster-lib/addon/spire.go, docs/contributors/index.md]
after: [T-0009]
usage:
  source: log
  seconds: 80
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 20
      output: 172
      cache_read: 1909089
      cache_write: 22536
      cost: 0.7611
---
# T-0012 Document the standalone RabbitMQ broker and where Signet delivery moved

## Work

Waits for T-0009: the docs describe where the `authstar` profile ends up delivering credentials, which that task settles.

- `design/system/profiles-and-addons.md`: rewrite the `rabbitmq` addon section and its row (plain image, the bootstrap Secret, no `Requires`, no Signet), add the Signet push and any kickr upgrade to the `authstar` profile's RabbitMQ provisioning step, drop the paragraph that says the addon depends on `signet` without requiring it, and link the new ADR.
- `design/system/overview.md`: say who runs `rabbitmq-kickr` now, or that nothing does.
- `design/tech/helm-charts.md`: update the images kluster builds and the RabbitMQ image the addon installs.
- `docs/users/index.md`: the RabbitMQ rows say the credential lives in the bootstrap Secret, how to read it, and that `--addon rabbitmq` works on any profile.
- Bump each file's `updated`.

## Done when

- The four documents say how it works now and link the ADR where they explain the decision.
- `make lint-md` and `flai check --strict` are clean.

## Notes
