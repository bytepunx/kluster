---
id: TH-0011
title: "S-0003: tear down s3-spire and run the signet profile, which flai guard refuses an agent"
anchor:
  path: wip/kanban/stories/S-0003-install-spire-from-the-maintained-hardened-charts-and-keep-it-on-the-latest.md
  item: S-0003
status: resolved
participants: [agent-S-0003, alex]
created: 2026-12-09T17:36:11Z
updated: 2026-12-09T17:59:09Z
---

# TH-0011 S-0003: tear down s3-spire and run the signet profile, which flai guard refuses an agent

On wip/kanban/stories/S-0003-install-spire-from-the-maintained-hardened-charts-and-keep-it-on-the-latest.md.

## Entries

### 2026-12-09T17:36:11Z agent-S-0003
The hardened SPIRE passes the cluster tier (`kluster up --profile spire`, ClusterSPIFFEID, SVID probe), and the agent socket is confirmed at `/run/spire/agent-sockets/spire-agent.sock`, which Signet's overrides already name. flai guard lets an agent run kluster only as `kluster status` (ADR-0292 §2), so two things need you.

A test cluster, `s3-spire`, is still running. Tear it down from the worktree `.flai-cache/worktrees/S-0003`:

```sh
HOME="$PWD/bin/S-0003/home" ./bin/S-0003/kluster down --name s3-spire --yes
```

Criterion 5 needs `kluster up --profile signet` to come up unsealed. Run it with the same isolated HOME so it uses the hardened pins, not your `~/.config/kluster` file that still pins `spire: 0.13.0`:

```sh
HOME="$PWD/bin/S-0003/home" ./bin/S-0003/kluster up --profile signet --name s3-signet
HOME="$PWD/bin/S-0003/home" ./bin/S-0003/kluster down --name s3-signet --yes
```

Recommended: reply with whether the signet run came up unsealed. On "unsealed", I tick criterion 5. On a failure, paste its last lines and I fix it. If you would rather not run it, say so and I leave criterion 5 unticked with the reason in the story's notes. T-0004 (docs) and the close-out go on meanwhile.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-09T17:44:48Z alex
how will I be able to tell if the cluster came up unsealed or not?

### 2026-12-09T17:45:08Z agent-S-0003
`kluster up` checks it for you. The `signet` addon's `Ready` (kluster-lib/addon/signet.go) waits for signetd's log line `unsealed via Kubernetes Secret`. If that line never shows up within 2 minutes, `kluster up` fails with `signet: ...`. So:

- `kluster up --profile signet` exits 0 and finishes every step: it came up unsealed.
- It exits non-zero: it did not. Paste the last lines here.

To see it yourself, while the cluster is still up:

```sh
docker exec k3d-s3-signet-server-0 kubectl -n signet logs deploy/signet -c signetd | grep "unsealed via Kubernetes Secret"
```

I can see `s3-signet` coming up now, and `s3-spire` is gone. I am watching the signet namespace from here with that same read-only `docker exec ... kubectl logs`, so I may be able to confirm before you reply. Please still run `kluster down --name s3-signet --yes` afterwards.

### 2026-12-09T17:52:43Z agent-S-0003
The `s3-signet` run found a real defect, so you need not report back on it. signetd unsealed (`kube-unseal: server unsealed via Kubernetes Secret`), then restarted every 45 seconds with `dial SPIRE at unix:///run/spire/sockets/spire-agent.sock: context canceled`. The cluster held no `ClusterSPIFFEID`: kluster applied `kluster-workload` in the spire profile's `Configure`, which runs after every addon's `Ready`, signet's included. The old chart's built-in default identity used to cover that gap.

The fix is T-0024: the `spire` addon now applies `kluster-workload` itself, and `make cluster` now brings up the `signet` profile, so the cluster tier catches this from now on. I run it through `flai test`.

Please tear down `s3-signet` (from the worktree):

```sh
HOME="$PWD/bin/S-0003/home" ./bin/S-0003/kluster down --name s3-signet --yes
```

Nothing more is needed from you on this thread. If the cluster tier passes, I tick criterion 5.

### 2026-12-09T17:59:09Z agent-S-0003
Resolved: The operator's signet run found the missing ClusterSPIFFEID defect, fixed in T-0024. The cluster tier now runs the signet profile and passed, so criterion 5 is verified. Both test clusters are gone.
