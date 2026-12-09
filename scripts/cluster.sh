#!/usr/bin/env sh
# Full cluster test, run when a story enters review: builds kluster and brings up
# two real k3d clusters, one after the other, tearing each down.
#
# 1. The signet profile. It includes the spire profile, whose Configure step
#    proves SVID issuance end to end with a probe pod (ADR-0005), and the signet
#    addon's Ready proves signetd got its SVID and came up unsealed.
# 2. The spire profile with the rabbitmq addon. It proves the shared broker
#    stands alone (ADR-0009): it is ready with no Signet in the cluster, and the
#    credential in its rabbitmq-credentials Secret authenticates against the
#    broker.
#
# Needs a running Docker daemon and network access to pull images and charts;
# takes minutes.
set -eu
cd "$(dirname "$0")/.."

if ! docker info >/dev/null 2>&1; then
  echo "cluster.sh: Docker is not reachable; the cluster tier needs a running Docker daemon" >&2
  exit 1
fi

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

name=""
cleanup() {
  if [ -n "$name" ]; then
    "$bin" down --name "$name" --yes >/dev/null 2>&1 || true
  fi
  rm -rf "$testhome"
}
trap cleanup EXIT INT TERM

fail() {
  echo "cluster.sh: $*" >&2
  exit 1
}

# kctl runs the kubectl k3s bundles on the cluster's server node, so the test
# needs no kubectl on the host.
kctl() { docker exec "k3d-$name-server-0" kubectl "$@"; }

# up brings a cluster up under the name it is given, with the remaining
# arguments, and checks kluster status lists it.
up() {
  name="$1"
  shift
  echo "cluster.sh: kluster up $* --name $name"
  "$bin" up "$@" --name "$name"
  echo "cluster.sh: kluster status"
  "$bin" status | grep -q "^$name "
}

down() {
  echo "cluster.sh: kluster down --name $name"
  "$bin" down --name "$name" --yes
  name=""
}

up "kluster-it-$$-signet" --profile signet
down

up "kluster-it-$$-rabbitmq" --profile spire --addon rabbitmq

echo "cluster.sh: check rabbitmq/rabbitmq-credentials exists"
kctl -n rabbitmq get secret rabbitmq-credentials >/dev/null 2>&1 ||
  fail "Secret rabbitmq/rabbitmq-credentials is missing; the rabbitmq addon must write it"

echo "cluster.sh: check no signet namespace exists"
if kctl get namespace signet >/dev/null 2>&1; then
  fail "namespace signet exists; the rabbitmq addon must install without Signet"
fi

echo "cluster.sh: check the bootstrap credential authenticates"
user="$(kctl -n rabbitmq get secret rabbitmq-credentials -o jsonpath='{.data.username}' | base64 -d)"
pass="$(kctl -n rabbitmq get secret rabbitmq-credentials -o jsonpath='{.data.password}' | base64 -d)"
[ -n "$user" ] && [ -n "$pass" ] ||
  fail "rabbitmq/rabbitmq-credentials has an empty username or password"
kctl -n rabbitmq exec rabbitmq-0 -- rabbitmqctl authenticate_user "$user" "$pass" >/dev/null ||
  fail "the credential in rabbitmq/rabbitmq-credentials does not authenticate against rabbitmq-0"

down
trap - EXIT INT TERM
rm -rf "$testhome"
echo "cluster.sh: pass"
