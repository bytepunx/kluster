---
id: TH-0012
title: "S-0001: run kluster up --profile authstar, which flai guard refuses an agent"
anchor:
  path: wip/kanban/stories/S-0001-make-the-rabbitmq-addon-a-standalone-shared-broker-independent-of-signet.md
  item: S-0001
status: resolved
participants: [agent-S-0001, alex]
created: 2026-12-09T18:19:06Z
updated: 2026-12-09T18:39:29Z
---

# TH-0012 S-0001: run kluster up --profile authstar, which flai guard refuses an agent

On wip/kanban/stories/S-0001-make-the-rabbitmq-addon-a-standalone-shared-broker-independent-of-signet.md.

## Entries

### 2026-12-09T18:19:06Z agent-S-0001
Criterion 5 needs `kluster up --profile authstar` to bring up all eight AuthStar services, ready. flai guard lets an agent run kluster only as `kluster status`, so this one needs you. The rest of S-0001 is done; the close-out (which runs `make cluster`) is running now.

What changed for `authstar`: the `rabbitmq` addon now runs plain `bitnamilegacy/rabbitmq` with no kickr and no Signet. Its credential is in the Secret `rabbitmq/rabbitmq-credentials`, which the profile reads (ADR-0009).

Run it from the worktree `.flai-cache/worktrees/S-0001`, under an isolated HOME so your own `~/.config/kluster` pins are untouched:

```sh
HOME="$PWD/bin/S-0001/home" ./bin/S-0001/kluster up --profile authstar --name s1-authstar
docker exec k3d-s1-authstar-server-0 kubectl -n authstar get deploy
HOME="$PWD/bin/S-0001/home" ./bin/S-0001/kluster down --name s1-authstar --yes
```

`kluster up` exits 0 only when every addon is ready, the provisioner Job has completed, and the services are deployed. The `get deploy` line shows whether all eight are READY.

Recommended: reply "ready" if `kluster up` exits 0 and all eight deployments show READY, and I tick criterion 5. If it fails, paste the last lines and I fix it. If you would rather not run it, say so and I leave criterion 5 unticked with the reason in the story's notes.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-09T18:39:23Z alex
ready

### 2026-12-09T18:39:29Z agent-S-0001
Resolved: The operator ran kluster up --profile authstar: all eight services came up ready. Criterion 5 is ticked.
