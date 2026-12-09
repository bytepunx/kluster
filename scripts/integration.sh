#!/usr/bin/env sh
# Integration tests against real adapters: builds kluster and brings up a real
# k3d cluster with the spire profile, whose Configure step proves SVID issuance
# end to end with a probe pod (ADR-0005), then tears it down. Needs a running
# Docker daemon and network access to pull images and charts; takes minutes.
set -eu
cd "$(dirname "$0")/.."

if ! docker info >/dev/null 2>&1; then
  echo "integration.sh: Docker is not reachable; the integration tier needs a running Docker daemon" >&2
  exit 1
fi

name="kluster-it-$$"
bin="$(mktemp -d)/kluster"
echo "integration.sh: building kluster"
go build -o "$bin" ./kluster

cleanup() { "$bin" down --name "$name" --yes >/dev/null 2>&1 || true; }
trap cleanup EXIT INT TERM

echo "integration.sh: kluster up --profile spire --name $name"
"$bin" up --profile spire --name "$name"
echo "integration.sh: kluster status"
"$bin" status | grep -q "^$name "
echo "integration.sh: kluster down --name $name"
"$bin" down --name "$name" --yes
trap - EXIT INT TERM
echo "integration.sh: pass"
