---
id: T-0038
type: task
nature: improvement
title: Kill and resume a kluster up in the cluster test tier
status: done
parent: S-0009
owner: alex
created: 2026-12-10T20:24:40Z
updated: 2026-12-10T21:25:54Z
transitions:
  - to: ready
    at: 2026-12-10T20:52:54Z
    by: agent-S-0009
  - to: in-progress
    at: 2026-12-10T20:52:54Z
    by: agent-S-0009
  - to: done
    at: 2026-12-10T21:25:54Z
    by: agent-S-0009
stream: S-0009
tags: [kluster]
touches: [scripts/cluster.sh, kluster-lib/addon/argocd.go, kluster-lib/addon/certmanager.go, kluster-lib/addon/clickhouse.go, kluster-lib/addon/dex.go, kluster-lib/addon/observability.go, kluster-lib/addon/postgres.go, kluster-lib/addon/rabbitmq.go, kluster-lib/addon/release.go, kluster-lib/addon/release_test.go, kluster-lib/addon/signet.go, kluster-lib/addon/spire.go, kluster-lib/addon/tracing.go, kluster-lib/addon/traefik.go]
after: [T-0034, T-0036]
usage:
  source: log
  seconds: 1980
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 22
      output: 11007
      cache_read: 2333037
      cache_write: 57966
      cost: 1.1108
---
# T-0038 Kill and resume a kluster up in the cluster test tier

## Work

Waits for T-0036, whose output it checks, and T-0034, so that the tier runs on all the story's code.

The unit tests use fakes, so they never meet a real half-made Helm release. In `scripts/cluster.sh`, make the second cluster, the `spire` profile with the `rabbitmq` addon, the one that proves the resume, so the tier adds little time:

1. Start `kluster up` in the background and send it SIGKILL during an addon's install, after the first addon is done.
2. Check `kluster status` lists the cluster as incomplete and names `rabbitmq` as missing.
3. Run the same `kluster up` again, and check it ends 0 and `kluster status` says complete.
4. Run it once more, and check it refuses.

The existing RabbitMQ checks then run on the resumed cluster. Keep the cleanup trap working when the background run is killed. The signet run's status should say complete.

Run it through `flai test`: earlier stories found that `flai guard` refuses an agent a `kluster up` of its own (TH-0011, TH-0012).

## Done when

- The cluster tier passes with the kill and the resume in it.
- The script leaves no cluster behind when it fails partway.

## Notes
