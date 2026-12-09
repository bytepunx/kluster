#!/usr/bin/env sh
# Smoke tests: the built CLI starts and answers its commands without a cluster.
set -eu
cd "$(dirname "$0")/.."
bin="$(mktemp -d)/kluster"
echo "smoke.sh: building kluster"
go build -o "$bin" ./kluster
for args in "--help" "up --help" "down --help" "status --help" "use --help" "kubeconfig --help" "charts --help" "setup --help"; do
  echo "smoke.sh: kluster $args"
  # shellcheck disable=SC2086
  "$bin" $args >/dev/null
done
echo "smoke.sh: pass"
