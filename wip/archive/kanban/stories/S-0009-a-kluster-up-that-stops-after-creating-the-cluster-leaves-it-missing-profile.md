---
id: S-0009
type: story
nature: remediation
title: A kluster up that stops after creating the cluster leaves it missing profile addons, which kluster status reports as running and kluster up cannot finish
status: done
owner: alex
created: 2026-12-10T06:31:10Z
updated: 2026-12-10T23:03:02Z
transitions:
  - to: ready
    at: 2026-12-10T20:35:55Z
    by: alex
  - to: in-progress
    at: 2026-12-10T20:36:00Z
    by: agent-S-0009
  - to: review
    at: 2026-12-10T21:26:49Z
    by: agent-S-0009
  - to: in-progress
    at: 2026-12-10T21:38:31Z
    by: flai
  - to: review
    at: 2026-12-10T21:40:28Z
    by: agent-S-0009
  - to: in-progress
    at: 2026-12-10T21:51:36Z
    by: flai
  - to: review
    at: 2026-12-10T22:10:34Z
    by: agent-S-0009
  - to: done
    at: 2026-12-10T23:03:02Z
    by: alex
tags: [kluster-lib]
touches: [kluster-lib/cluster/cluster.go, kluster/cmd/status.go, kluster/cmd/up.go, docs/users/index.md, CHANGELOG.md, kluster-lib/cluster/cluster_test.go, kluster-lib/cluster/state.go, kluster-lib/cluster/state_test.go, kluster-lib/addon/release.go, kluster-lib/addon/release_test.go, kluster-lib/addon/probe.go, kluster-lib/addon/signet.go, kluster-lib/profile/authstar.go, kluster-lib/profile/authstar_services.go, kluster-lib/profile/authstar_services_test.go, design/system/overview.md, design/system/profiles-and-addons.md, scripts/cluster.sh, design/adrs/0012-kluster-keeps-a-cluster-s-progress-in-the-cluster-in-a-configmap-in-kube-system.md, design/adrs/README.md, kluster-lib/addon/traefik.go, kluster-lib/cluster/lock.go, kluster/cmd/status_test.go, kluster-lib/addon/argocd.go, kluster-lib/addon/certmanager.go, kluster-lib/addon/clickhouse.go, kluster-lib/addon/dex.go, kluster-lib/addon/observability.go, kluster-lib/addon/postgres.go, kluster-lib/addon/rabbitmq.go, kluster-lib/addon/spire.go, kluster-lib/addon/tracing.go, design/issues/I-0006-the-cluster-tier-s-rabbitmq-credential-check-fails-intermittently-because-the.md, design/issues/summary.md, kluster-lib/addon/rabbitmq_test.go]
agent:
  harness: claude-code
usage:
  source: log
  seconds: 4309
  priced_by: harness
  turns:
    - day: 2026-12-10
      test_runs: 6
      work: 42
  models:
    - model: claude-opus-5-5
      input: 146
      output: 73276
      cache_read: 15531006
      cache_write: 385880
      cost: 7.3945
  strategic:
    - kind: planner
      seconds: 877
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 46
          output: 25090
          cache_read: 3825558
          cache_write: 216037
          cost: 2.9954
    - kind: orchestrator
      seconds: 40
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 33
          output: 207
          cache_read: 744503
          cache_write: 333633
          cost: 1.1154
forecast:
  duration: 2h
  delivery: 2026-12-11T00:38:00Z
  basis: "Its own forecast of 2h; 3rd in the pull order with an in-progress limit of 2, behind S-0005 and S-0006."
  by: flai
  at: 2026-12-10T20:35:37Z
finalized:
  by: alex
  at: 2026-12-10T20:35:50Z
---
# S-0009 A kluster up that stops after creating the cluster leaves it missing profile addons, which kluster status reports as running and kluster up cannot finish

## Goal

`kluster up --profile authstar` can end with a cluster that is missing some of its profile's addons, and nothing afterwards shows it. On 2026-12-09 authstar's `authstar-integration` cluster was created at 13:28 MST. Its addons up to Postgres went in (Postgres was Ready at 13:36:42). ClickHouse, the profile's last addon, never did: there was no `clickhouse` namespace, Helm release, or pulled image. The profile's `Configure` step presumably never ran either. The run's own output was not kept, so it is unknown whether `Up` returned an error or the process was stopped. Either way the result was the same:

- `kluster status` (and `flai kluster status`) reported the cluster as `running` like any complete one.
- Running `kluster up` again is refused because the cluster exists, so the only way to finish it is `kluster down` and a full rebuild.
- Downstream tools went ahead regardless. authstar's `flai serve` promoted main into the cluster, and the chart's `db-init` Job failed deep in a Helm hook with `curl: (6) Could not resolve host: clickhouse.clickhouse.svc.cluster.local`.

`cluster.Up` records nothing about how far it got. A failed or stopped run therefore leaves a half-made cluster that looks the same as a finished one.

Make a half-made cluster visible, and make it possible to finish it without destroying it.

## Acceptance criteria
- [x] `kluster status` reports each cluster as complete or incomplete. For an incomplete one it names the profile addons that are not installed and Ready, and whether the profiles' `Configure` ran. This holds whether `Up` failed on an addon or the process was killed partway.
- [x] `kluster up` against an existing kluster-managed cluster that is incomplete installs the missing addons in dependency order, waits for each to be Ready, and runs the profiles' `Configure`. It does not refuse because the cluster exists, and it does not touch addons that are already Ready. A complete cluster still makes `kluster up` refuse as today.
- [x] The guidance printed when `Up` fails after the cluster is created names the resume path as well as `kluster down`.
- [x] Tests in `kluster-lib/cluster` that need no real cluster cover both paths: an `Up` that stops after one addon leaves an incomplete cluster with that addon named missing, and a resumed `Up` completes it.
- [x] docs/users/index.md and the changelog's Unreleased section describe the incomplete state and how to finish it.

## Tasks
- T-0032 Add the cluster state marker, a ConfigMap holding how far kluster up got
- T-0033 Make addon installs and the SVID probe safe to run again after an interrupted run
- T-0034 Make the authstar profile's Configure safe to run again after a failed run
- T-0035 Record progress in cluster.Up, resume an incomplete cluster, and report completeness in Status
- T-0036 Show completeness in kluster status and the resume in kluster up
- T-0037 Describe the incomplete state and the resume in the user guide, changelog, and design
- T-0038 Kill and resume a kluster up in the cluster test tier

## Notes

Reported from authstar on 2026-12-10 while diagnosing its failed promotion of main (authstar TH-0217): `.flai-cache/kluster/logs/authstar/deploy.log` in authstar. Related: S-0008, the spire pin failure that left the same cluster half-made earlier the same day. That one fails before creating the cluster once fixed. This story covers any addon failure or interruption after the cluster is created.

A way to record progress, for the planner to weigh: write a marker into the cluster (for example a ConfigMap in `kube-system` holding the profile, addon list, and those done) as each addon becomes Ready and after `Configure`. `status` and a resumed `up` would read it, falling back to each addon's `Ready` check for clusters made before the marker existed.

### Planning

Approach: the marker, a ConfigMap in `kube-system`, written right after the cluster is created and after each addon's `Install`, each addon's `Ready`, and each profile's `Configure`. It records `Install` and `Ready` apart because `Ready` alone can pass on a half-finished `Install`: SPIRE's passes before `kluster-workload` is applied.

Weighed and not followed: the `Ready` fallback for a cluster with no marker. Nothing records which profile such a cluster should have, and k3d lists clusters kluster did not make, so guessing could install addons into someone else's cluster. `status` shows it as `unknown`, and `up` refuses as today. The plan's thread asks the operator to overrule this if it is wrong.

Touches:

| Path | Source | Why |
|------|--------|-----|
| `kluster-lib/cluster/cluster.go` | declared | `Up` records progress and resumes; `Status` reports completeness; the failure guidance. |
| `kluster/cmd/status.go`, `kluster/cmd/up.go` | declared | Status columns; the resumed `up`. |
| `docs/users/index.md`, `CHANGELOG.md` | declared | Last criterion. |
| `kluster-lib/cluster/cluster_test.go` | co-change | Tests of the failed and the resumed `Up`. |
| `kluster-lib/cluster/state.go`, `state_test.go` | layout | New: the marker's type, read, and write. |
| `kluster-lib/addon/release.go`, `release_test.go` | layout | New: clears a Helm release a killed run left pending, which Helm refuses to upgrade. |
| `kluster-lib/addon/probe.go`, `kluster-lib/addon/signet.go` | layout, co-change | The probe pod's create fails if a killed run left the pod; signet's `Install` makes a new audit chain key each run. |
| `kluster-lib/profile/authstar.go`, `authstar_services.go`, `authstar_services_test.go` | co-change, layout | A failed Job left by the first run fails the resumed `Configure` at once; operator tokens are regenerated on each run. |
| `design/system/overview.md`, `design/system/profiles-and-addons.md` | design | Both describe `Up` as create-only; the first says a failure means `kluster down`. |
| `scripts/cluster.sh` | layout | The cluster tier kills an `up` and resumes it, the only test that meets a real pending Helm release. |

Left out: `kluster-lib/provider/`. `Provider.List` already says whether a cluster exists and runs. The ADR for the marker adds itself to the touches through `flai adr new --commit`; its folder is shared.

Figures:

- Forecast: `flai forecast` gave 16m. Raised to 2h: seven tasks over three Go packages and a cluster tier that takes minutes. S-0001, with six tasks, took 55m of cycle time. Delivery is flai's implied start plus 2h, and assumes the operator finalizes the stories ahead.
- Cost of delay: no value yet. The story has no inputs and no epic, and `planning.hour_rate` is unset (TH-0007). Asked on the plan's thread.

No `after`: the story reads nothing an open story writes. S-0008 changes `versions.Ensure`, which `Up` already calls, and this story's work does not depend on the change.
- 2026-12-10T21:38:31Z: moved to in-progress: rebase and resolve job S-0009-20261210T213821Z: story/S-0009's close-out after its clean rebase onto main stopped at lint with 1 finding; its output is in /home/alex/git/bytepunx/kluster/.flai-cache/verify/jobs/S-0009.log; its agent fixes it, closes out again, and moves it to review
- 2026-12-10T21:51:36Z: moved to in-progress: state job S-0009-20261210T214037Z on entering review: suite cluster failed: flai verify S-0009 --all --suite cluster exited 1: verify: S-0009 stopped at cluster (exit 1); its output is in /home/alex/git/bytepunx/kluster/.flai-cache/verify/jobs/S-0009.state.log
