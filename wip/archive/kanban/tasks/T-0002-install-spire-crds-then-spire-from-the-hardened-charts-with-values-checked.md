---
id: T-0002
type: task
nature: remediation
title: Install spire-crds then spire from the hardened charts with values checked against the chart
status: done
parent: S-0003
owner: alex
created: 2026-12-09T16:35:55Z
updated: 2026-12-09T17:25:03Z
transitions:
  - to: ready
    at: 2026-12-09T17:16:29Z
    by: agent-S-0003
  - to: in-progress
    at: 2026-12-09T17:16:29Z
    by: agent-S-0003
  - to: done
    at: 2026-12-09T17:25:03Z
    by: agent-S-0003
stream: S-0003
tags: [kluster-lib]
touches: [kluster-lib/addon/spire.go, kluster-lib/addon/spire_test.go]
usage:
  source: log
  seconds: 514
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 40
      output: 10126
      cache_read: 2925296
      cache_write: 66201
      cost: 1.224
---
# T-0002 Install spire-crds then spire from the hardened charts with values checked against the chart

## Work

In `kluster-lib/addon/spire.go`, change the repository to `https://spiffe.github.io/helm-charts-hardened/` and install two Helm releases in `spire-system`: `spire-crds` first, at `versions.For("spire-crds")`, then `spire`, at `versions.For("spire")`. `Uninstall` removes `spire`, then `spire-crds`.

Rewrite `spireValues` for the hardened chart's schema, reading the chart's own `values.yaml` at the pinned version: `global.spire.trustDomain`, `global.spire.clusterName`, the Controller Manager, and the SPIFFE CSI driver. Keep the install and delete hooks off if the chart still has them. Check whether the chart creates default `ClusterSPIFFEID`s and a `className` the Controller Manager filters on; record what you find in this task's Notes, since the next task applies kluster's own `ClusterSPIFFEID` against it.

Check that `Ready` still finds `spire-server` (StatefulSet), `spire-agent` (DaemonSet), and the agent pods by the labels it selects; the hardened chart may name or label them differently.

Add `kluster-lib/addon/spire_test.go`: `spireValues` parses as YAML and carries the trust domain at each key the chart reads.

Waits for nothing: it is in the first layer with the catalog task. It calls `versions.For` by name, which needs no change in the catalog to compile.

## Done when

- `Install` installs `spire-crds`, then `spire`, from the hardened repository; `Uninstall` removes both.
- Each key in `spireValues` is one the chart's `values.yaml` at the pinned version defines, and the Notes name that version.
- `Ready`'s resource names and label selectors match the hardened chart.
- `kluster-lib/addon/spire_test.go` passes, and `flai test` passes on `kluster-lib/addon/`.

## Notes

Read against `spire` 0.31.1 (SPIRE 1.16.0, Controller Manager 0.8.1, CSI driver 0.4.0) and `spire-crds` 0.6.1, rendered with `helm template`.

- `spire-crds` holds only the three CRDs, marked `helm.sh/resource-policy: keep`; the `spire` chart installs none.
- With `global.spire.recommendations.enabled: false`, the default, everything installs in the release namespace, `spire-system`.
- The Controller Manager's `className` defaults to `spire-system-spire` and `watchClassless` to false, so kluster sets `watchClassless: true` to reconcile its classless `kluster-workload`.
- The chart's `default` and `oidc-discovery-provider` `ClusterSPIFFEID`s are turned off; `test-keys` stays, covering only the chart's test pod in `spire-system`.
- Server: StatefulSet `spire-server`, health on 8080 `/ready`. Agent: DaemonSet `spire-agent`, labels `app.kubernetes.io/name=agent,app.kubernetes.io/instance=spire`, health on 9982 (was 9980).
- Agent Workload API socket per the templates: `/run/spire/agent-sockets/spire-agent.sock` on the node; T-0003 confirms it.
- The chart's own templates use `{{ .PodSpec.ServiceAccountName }}`; kluster's `kluster-workload` uses `{{ .PodMeta.ServiceAccountName }}`, for T-0003 to check.
