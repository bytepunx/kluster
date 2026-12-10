---
title: Contributors guide
updated: 2026-12-10
status: active
---

# kluster for contributors

kluster is a Go workspace (`go.work`) of two modules, `kluster-lib` (all automation) and `kluster` (the thin CLI), plus two container images under `images/`. Start with [the system overview](../../design/system/overview.md) and the [design constraints in CLAUDE.md](../../CLAUDE.md#design-constraints).

## Prerequisites

| Tool | For |
|------|-----|
| Go 1.26.3 or later | Building and testing |
| Docker | `make cluster`, and running kluster at all |
| golangci-lint v2 | `make lint` and the `lint` tier, so every close-out that changes Go code; `make tools` installs it |
| markdownlint-cli2 | `make lint-md` |
| [flai](https://github.com/bytepunx/system-flow-template) | `make check`, and the story workflow |

## Build, test, lint

| Command | Does |
|---------|------|
| `make build` | Builds `bin/kluster` |
| `make install` | `go install`s the CLI |
| `make test` | `go vet` and `go test` over both modules; fast, no cluster |
| `make integration` | Builds kluster and resolves every chart and release manifest against its real upstream, in a throwaway `HOME`. Needs network, not Docker; about 20 seconds |
| `make cluster` | Builds kluster, brings up a real k3d cluster with the `signet` profile (which includes `spire` and its SVID probe, and waits for signetd to come up unsealed) under a throwaway `HOME`, so chart versions resolve fresh and your own config is untouched, checks `status`, and tears it down. Then brings up `spire` with `--addon rabbitmq` and checks that `rabbitmq/rabbitmq-credentials` exists, that there is no `signet` namespace, and that the credential authenticates against the broker ([ADR-0009](../../design/adrs/0009-rabbitmq-is-a-shared-broker-independent-of-signet.md)). Needs Docker; takes about 12 minutes |
| `make smoke` | Builds kluster and checks every command answers `--help` |
| `make lint` | `scripts/lint.sh`: golangci-lint over both modules, configured by `.golangci.yml` |
| `make lint-md` | markdownlint over every markdown file |
| `make check` | `flai check --strict`: the repository against the system-flow standard |
| `make tidy` | `go mod tidy` in both modules, then `go work sync` |

The `kluster` module's `go.mod` replaces `github.com/bytepunx/kluster-lib` with `../kluster-lib`, so `go install github.com/bytepunx/kluster/kluster@latest` does not work; install from a release or from a clone.

## Test tiers in the story workflow

| Tier | Suite | Runs |
|------|-------|------|
| `markdown`, `lint`, `test` | `static`, `static`, `behavior` | In every close-out, for the paths they select |
| `integration`, `smoke` | `integration`, `smoke` | In every close-out |
| `cluster` | `cluster` | When a story that changes Go code enters review; its acceptance needs it passed. Not in the close-out or in `flai test` on paths, so a story's agent needs no Docker |

`design/workflows/board.md` sets this: the move to review verifies the first four suites, the `review` state runs `cluster`, and the acceptance verifies every suite. The manifest marks `cluster` `all_only`, so `flai test` on a Go path never starts it; run it by name with `flai test cluster` or `make cluster`.

## Where a change goes

| Change | Where |
|--------|-------|
| A new chart or manifest to install | A new file in `kluster-lib/addon/` implementing `Addon`, registered in the addon registry, with a `versions.Catalog` entry if it comes from a Helm repository or GitHub release |
| A new named stack | A new file in `kluster-lib/profile/` implementing `Profile` |
| A new flag or command | `kluster/cmd/`, calling into `kluster-lib`; no automation logic in the CLI |
| A new runtime | `kluster-lib/provider/`, implementing `Provider` |

Every behaviour change updates [the users guide](../users/index.md) and [the system design](../../design/system/README.md) in the same commit, and a dependency change updates [design/tech](../../design/tech/README.md).

## Commits and releases

Commits follow [Conventional Commits](https://www.conventionalcommits.org/) (`feat:`, `fix:`, `chore:`, with an optional scope such as `feat(authstar):`), with the story in brackets, as [the git convention](../../design/conventions/git.md) says.

`flai release --pending` publishes. It tags each component as `<name>/vX.Y.Z`, `kluster/v1.4.0` for example, bumping from that component's highest tag by what was accepted since, and pushes the tags ([ADR-0010](../../design/adrs/0010-flai-release-owns-kluster-s-version-line-continuing-release-please-s-v1-tags-as.md)). The line continues release-please's `v1.0.0` to `v1.4.0`: `kluster/v1.4.0` and `kluster-lib/v1.4.0` sit on the `v1.4.0` commit and are already pushed, so the next release counts up from 1.4.0 ([ADR-0011](../../design/adrs/0011-flai-s-version-line-continues-from-v1-4-0-release-please-s-last-release.md)). `make seed-release-tags` recreates them in a clone that somehow lacks them. A pushed `kluster/v*` tag runs the release workflow, which creates the GitHub Release, builds the binaries with the version without its `kluster/` prefix, publishes checksums, and attaches build provenance attestations. Stories write their `CHANGELOG.md` lines under `## Unreleased`.

| Workflow | Runs |
|----------|------|
| `ci.yml` | Build, `make test`, golangci-lint, govulncheck (not required while [I-0001](../../design/issues/I-0001-govulncheck-reports-go-2026-5746-in-docker-docker-with-no-fix-upstream.md) is open) |
| `images.yml` | Builds and pushes `bytepunx/rabbitmq-kickr` and `bytepunx/rabbitmq-provisioner` when their folders change on `main` |
| `release-build.yml` | On a pushed `kluster/v*` tag: the GitHub Release, binaries, checksums, and attestations |
| `system-flow-check.yml` | `flai check` on the repository |
