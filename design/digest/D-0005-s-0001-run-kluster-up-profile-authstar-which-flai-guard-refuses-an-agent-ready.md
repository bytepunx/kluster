---
id: D-0005
title: "S-0001: run kluster up --profile authstar, which flai guard refuses an agent: ready"
kind: answer
sources: [TH-0012]
topics: [rabbitmq, signet, authstar, kluster-lib, go, code, all]
paths: [kluster-lib/addon/rabbitmq.go, kluster-lib/addon/rabbitmq-topology-operator.go, kluster-lib/profile/authstar.go, kluster-lib/profile/authstar_services.go, design/system/profiles-and-addons.md, docs/users/index.md, design/adrs/README.md, kluster-lib/profile/authstar_services_test.go, kluster-lib/addon/requires_test.go, scripts/cluster.sh, design/system/overview.md, design/tech/helm-charts.md, design/adrs/0009-rabbitmq-is-a-shared-broker-independent-of-signet.md, kluster-lib/addon/rabbitmq_test.go, docs/contributors/index.md, kluster-lib/addon/spire.go]
date: 2026-12-09
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0005 S-0001: run kluster up --profile authstar, which flai guard refuses an agent: ready

The operator, alex, answered TH-0012 at 2026-12-09T18:39:23Z.

What was asked:

```text
Criterion 5 needs `kluster up --profile authstar` to bring up all eight AuthStar services, ready. flai guard lets an agent run kluster only as `kluster status`, so this one needs you. The rest of S-0001 is done; the close-out (which runs `make cluster`) is running now.
```

The answer:

```text
ready
```

Source: TH-0012.
