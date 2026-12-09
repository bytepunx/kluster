#!/usr/bin/env sh
# Full cluster test, run when a story enters review: builds kluster and brings up a real
# k3d cluster with the signet profile, then tears it down. The signet profile
# includes the spire profile, whose Configure step proves SVID issuance end to
# end with a probe pod (ADR-0005), and the signet addon's Ready proves signetd
# got its SVID and came up unsealed. Needs a running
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

# Run kluster under a throwaway HOME, so the test resolves chart versions
# fresh from the catalog rather than the user's ~/.config/kluster pin file,
# and writes no kubeconfig or state into the user's home. Docker's client
# configuration is kept from the real home.
export DOCKER_CONFIG="${DOCKER_CONFIG:-$HOME/.docker}"
testhome="$(mktemp -d)"
export HOME="$testhome"
unset XDG_CONFIG_HOME

cleanup() {
  "$bin" down --name "$name" --yes >/dev/null 2>&1 || true
  rm -rf "$testhome"
}
trap cleanup EXIT INT TERM

echo "cluster.sh: kluster up --profile signet --name $name"
"$bin" up --profile signet --name "$name"
echo "cluster.sh: kluster status"
"$bin" status | grep -q "^$name "
echo "cluster.sh: kluster down --name $name"
"$bin" down --name "$name" --yes
trap - EXIT INT TERM
rm -rf "$testhome"
echo "cluster.sh: pass"
