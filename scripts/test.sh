#!/usr/bin/env sh
# Behavior tests: fast, no external dependencies. Run on every iteration.
# go vet and go test over both Go modules of the workspace.
set -eu
cd "$(dirname "$0")/.."
echo "test.sh: go vet"
go vet github.com/bytepunx/kluster-lib/... github.com/bytepunx/kluster/...
echo "test.sh: go test"
go test github.com/bytepunx/kluster-lib/... github.com/bytepunx/kluster/...
