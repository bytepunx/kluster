---
id: D-0004
title: "S-0003: tear down s3-spire and run the signet profile, which flai guard refuses an agent: how will I be able to tell if the cluster came up unsealed or not?"
kind: answer
sources: [TH-0011]
topics: [spire, signet, kluster-lib, go, code, all]
paths: [kluster-lib/addon/spire.go, kluster-lib/versions/versions.go, kluster-lib/addon/signet.go, kluster-lib/profile/spire.go, design/system/profiles-and-addons.md, design/tech/helm-charts.md, docs/users/index.md, kluster-lib/versions/versions_test.go, kluster-lib/addon/spire_test.go, design/issues/I-0002-flai-check-finds-item-parent-list-outside-the-story-at-close-out.md, design/issues/summary.md, scripts/cluster.sh, design/adrs/0008-spire-is-installed-from-spiffe-s-hardened-charts-spire-crds-then-spire-pinned.md, design/adrs/README.md]
date: 2026-12-09
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0004 S-0003: tear down s3-spire and run the signet profile, which flai guard refuses an agent: how will I be able to tell if the cluster came up unsealed or not?

The operator, alex, answered TH-0011 at 2026-12-09T17:44:48Z.

What was asked:

```text
The hardened SPIRE passes the cluster tier (`kluster up --profile spire`, ClusterSPIFFEID, SVID probe), and the agent socket is confirmed at `/run/spire/agent-sockets/spire-agent.sock`, which Signet's overrides already name. flai guard lets an agent run kluster only as `kluster status` (ADR-0292 §2), so two things need you.
```

The answer:

```text
how will I be able to tell if the cluster came up unsealed or not?
```

Source: TH-0011.
