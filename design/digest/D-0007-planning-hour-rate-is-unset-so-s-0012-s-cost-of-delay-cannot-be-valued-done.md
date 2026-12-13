---
id: D-0007
title: "planning.hour_rate is unset, so S-0012's cost of delay cannot be valued: done"
kind: answer
sources: [TH-0025]
topics: [dex, configuration, kluster, go, kluster-lib, code, all]
paths: [kluster-lib/provider/provider.go, kluster-lib/addon/dex.go, kluster-lib/addon/dex_test.go, kluster-lib/cluster/state.go, kluster-lib/cluster/state_test.go, kluster/cmd/up.go, kluster/cmd/config.go, kluster/cmd/config_test.go, docs/users/index.md, design/system/profiles-and-addons.md]
date: 2026-12-13
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0007 planning.hour_rate is unset, so S-0012's cost of delay cannot be valued: done

The operator, alex, answered TH-0025 at 2026-12-13T11:03:33Z.

What was asked:

```text
S-0012 now has `time_lost_per_cycle: 30m`. Thank you for that input. `flai cod S-0012` still refuses, because it turns time into money with `planning.hour_rate`, and `system-flow.yaml` does not set it.
```

The answer:

```text
done
```

Source: TH-0025.
