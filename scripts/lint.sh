#!/usr/bin/env sh
# Lint both Go modules of the workspace with golangci-lint and .golangci.yml.
# golangci-lint comes from PATH, else from GOPATH/bin, where make tools puts it.
set -eu
cd "$(dirname "$0")/.."
lint="$(command -v golangci-lint || echo "$(go env GOPATH)/bin/golangci-lint")"
[ -x "$lint" ] || { echo "lint.sh: golangci-lint not found; run make tools" >&2; exit 1; }
echo "lint.sh: golangci-lint"
"$lint" run ./kluster-lib/... ./kluster/...
