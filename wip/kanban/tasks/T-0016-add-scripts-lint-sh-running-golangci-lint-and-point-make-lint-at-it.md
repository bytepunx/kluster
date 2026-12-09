---
id: T-0016
type: task
nature: improvement
title: Add scripts/lint.sh running golangci-lint and point make lint at it
status: backlog
parent: S-0006
owner: alex
created: 2026-12-09T17:17:52Z
updated: 2026-12-09T17:17:52Z
transitions: []
stream: S-0006
tags: [tooling, lint]
touches: [scripts/lint.sh, Makefile, scripts/README.md]
---
# T-0016 Add scripts/lint.sh running golangci-lint and point make lint at it

## Work

Write `scripts/lint.sh` in POSIX `sh` under `set -eu`, in the style of `scripts/test.sh`. It changes to the repository root and runs `golangci-lint run ./kluster-lib/... ./kluster/...` with `.golangci.yml`. It looks for `golangci-lint` on `PATH`, then in `$(go env GOPATH)/bin`, because agents may not have that folder on `PATH`. When neither has it, it exits non-zero, tells the reader to run `make tools`, and does not pass silently. Point the `lint` target of the `Makefile` at the script. Add the script's row to `scripts/README.md`, naming the `lint` tier that the next task declares. This task waits for nothing.

## Done when

- `scripts/lint.sh` exits 0 on the current tree and prints golangci-lint's findings.
- With a deliberate lint finding in a scratch Go file, it exits non-zero. Remove the file afterwards.
- `make lint` runs the script.
- `scripts/README.md` lists the script.

## Notes
