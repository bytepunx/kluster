---
id: T-0011
type: task
nature: improvement
title: Prove the standalone broker in the cluster test
status: in-progress
parent: S-0001
owner: alex
created: 2026-12-09T16:58:39Z
updated: 2026-12-09T18:08:28Z
transitions:
  - to: ready
    at: 2026-12-09T18:08:28Z
    by: agent-S-0001
  - to: in-progress
    at: 2026-12-09T18:08:28Z
    by: agent-S-0001
stream: S-0001
tags: [test, rabbitmq]
touches: [scripts/cluster.sh]
after: [T-0008]
---
# T-0011 Prove the standalone broker in the cluster test

## Work

Waits for T-0008: the cluster test can install the `rabbitmq` addon without Signet only once that task lands.

Change `scripts/cluster.sh` to bring the cluster up with `--profile spire --addon rabbitmq`, and after `kluster up` check, with `kubectl` against the cluster's kubeconfig, that the bootstrap Secret exists in the `rabbitmq` namespace and that no `signet` namespace exists. Keep the script POSIX `sh` under `set -eu`. If the added minutes make the tier too slow, say so on the story's thread instead and leave the script.

## Done when

- `make cluster` passes on a host with Docker, with the `rabbitmq` addon installed and ready and no Signet in the cluster. Write the run's last lines in this task's Notes.

## Notes
