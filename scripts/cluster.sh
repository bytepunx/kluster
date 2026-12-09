#!/usr/bin/env sh
# Full cluster test, run when a story enters review: builds kluster and brings up a real
# k3d cluster with the spire profile, whose Configure step proves SVID issuance
# end to end with a probe pod (ADR-0005), then tears it down. Needs a running
# Docker daemon and network access to pull images and charts; takes minutes.
set -eu
cd "$(dirname "$0")/.."

if ! docker info >/dev/null 2>&1; then
  echo "cluster.sh: Docker is not reachable; the cluster tier needs a running Docker daemon" >&2
  exit 1
fi

name="kluster-it-$$"
bin="$(mktemp -d)/kluster"
echo "cluster.sh: building kluster"
go build -o "$bin" ./kluster

cleanup() { "$bin" down --name "$name" --yes >/dev/null 2>&1 || true; }
trap cleanup EXIT INT TERM

echo "cluster.sh: kluster up --profile spire --name $name"
"$bin" up --profile spire --name "$name"
echo "cluster.sh: kluster status"
"$bin" status | grep -q "^$name "
echo "cluster.sh: kluster down --name $name"
"$bin" down --name "$name" --yes
trap - EXIT INT TERM
echo "cluster.sh: pass"
