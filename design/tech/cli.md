---
title: "Cobra and Viper"
updated: 2026-12-09
status: active
topics: [kluster]
---

# Cobra and Viper

| Module | Version | Used in |
|--------|---------|---------|
| `github.com/spf13/cobra` | v1.10.2 | `kluster/cmd/` |
| `github.com/spf13/viper` | v1.21.0 | `kluster/cmd/config.go`: `kluster.yaml` |

**Why:** commands, flags, and the project config file. Dependencies of the CLI only ([ADR-0002](../adrs/0002-kluster-lib-holds-all-automation-the-cli-is-a-thin-shell.md)).
