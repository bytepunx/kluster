---
title: "golangci-lint"
updated: 2026-12-10
status: active
topics: [testing, tooling]
---

# golangci-lint

| What | Version | Used in |
|------|---------|---------|
| golangci-lint in CI | v2.12.2, pinned | `.github/workflows/ci.yml`, and `.github/workflows/system-flow-check.yml` for the `lint` test tier |
| golangci-lint locally | v2, the latest when `make tools` ran | `scripts/lint.sh`: `make lint` and the `lint` test tier |

**Why:** one tool runs the Go linters and the `gofmt` check over both modules. `.golangci.yml`, in the version 2 format, configures it: the default linters plus `revive`'s `exported` rule. Version 1 cannot read that file.

The local version is not pinned to CI's, so the two can report different findings. CI's result decides.

**Considered:** `go vet` alone, which `scripts/test.sh` runs, misses unused code and unchecked errors.
