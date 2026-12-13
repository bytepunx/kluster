#!/usr/bin/env sh
# Full cluster test, run when a story enters review: builds kluster and brings up
# two real k3d clusters, one after the other, tearing each down.
#
# 1. The signet profile. It includes the spire profile, whose Configure step
#    proves SVID issuance end to end with a probe pod (ADR-0005), and the signet
#    addon's Ready proves signetd got its SVID and came up unsealed.
# 2. The spire profile with the rabbitmq addon. Its first kluster up is killed
#    while Helm installs SPIRE, and a second finishes the cluster. Then it proves
#    the shared broker stands alone (ADR-0009): it is ready with no Signet in the cluster, and the
#    credential in its rabbitmq-credentials Secret authenticates against the
#    broker.
#    The same cluster has the dex addon and a kluster.yaml whose dex block adds
#    a redirect URI and two static users, one by password and one by hash; the
#    killed run and the one that finishes it read the same file. It proves
#    Dex's config holds them, and that each user, and the default user, signs
#    in through the added redirect URI.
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
pid=""
cleanup() {
  if [ -n "$pid" ]; then
    kill -9 "$pid" 2>/dev/null || true
    pid=""
  fi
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

# status_line prints the cluster's line of kluster status.
status_line() { "$bin" status | grep "^$name "; }

# expect_complete checks kluster status reports the cluster complete.
expect_complete() {
  echo "cluster.sh: kluster status"
  line="$(status_line)" || fail "kluster status does not list $name"
  case "$line" in
    *" complete "*) ;;
    *) fail "kluster status does not report $name complete: $line" ;;
  esac
}

# up brings a cluster up under the name it is given, with the remaining
# arguments, and checks kluster status reports it complete.
up() {
  name="$1"
  shift
  echo "cluster.sh: kluster up $* --name $name"
  "$bin" up "$@" --name "$name"
  expect_complete
}

# up_killed starts a kluster up with the arguments it is given, and kills it
# while Helm is installing SPIRE, which leaves a release pending. The cluster's
# name is in $name.
up_killed() {
  echo "cluster.sh: kluster up $* --name $name, killed while Helm installs spire"
  "$bin" up "$@" --name "$name" &
  pid=$!
  tries=0
  until kctl -n spire-system get secrets -l owner=helm,name=spire,status=pending-install -o name 2>/dev/null | grep -q .; do
    kill -0 "$pid" 2>/dev/null || fail "kluster up ended before Helm began installing spire"
    tries=$((tries + 1))
    [ "$tries" -lt 600 ] || fail "Helm did not begin installing spire"
    sleep 1
  done
  kill -9 "$pid"
  wait "$pid" 2>/dev/null || true
  pid=""

  echo "cluster.sh: check kluster status reports it incomplete"
  line="$(status_line)" || fail "kluster status does not list $name"
  case "$line" in
    *" incomplete "*"spire"*"rabbitmq"*) ;;
    *) fail "kluster status does not report $name incomplete, missing spire and rabbitmq: $line" ;;
  esac
}

# dex_signs_in reports whether the user given by email and password signs in
# to Dex through the authorization-code flow of the static client authstar,
# with the redirect URI $dex_redirect: Dex must redirect there with a code. It
# runs curl from a pod in the cluster, where Dex's issuer resolves.
dex_signs_in() {
  pod="dex-signin-$$-$dex_tries"
  dex_tries=$((dex_tries + 1))
  kctl -n dex run "$pod" --restart=Never --image=curlimages/curl:8.11.1 \
    --env="EMAIL=$1" --env="PASSWORD=$2" --env="REDIRECT=$dex_redirect" --command -- sh -c '
      set -u
      base=http://dex.dex.svc.cluster.local:5556
      jar=/tmp/jar
      enc=$(printf %s "$REDIRECT" | sed "s/:/%3A/g; s#/#%2F#g")
      login=$(curl -sS -L -c "$jar" -b "$jar" -o /dev/null -w "%{url_effective}" \
        "$base/auth?client_id=authstar&redirect_uri=$enc&response_type=code&scope=openid+email&state=kluster")
      next=$(curl -sS -c "$jar" -b "$jar" -o /dev/null -w "%{redirect_url}" \
        --data-urlencode "login=$EMAIL" --data-urlencode "password=$PASSWORD" "$login")
      hops=0
      while [ -n "$next" ] && [ "$hops" -lt 5 ]; do
        case "$next" in
          "$REDIRECT?code="*) echo signed-in; exit 0 ;;
        esac
        case "$next" in /*) next="$base$next" ;; esac
        next=$(curl -sS -c "$jar" -b "$jar" -o /dev/null -w "%{redirect_url}" "$next")
        hops=$((hops + 1))
      done
      echo not-signed-in
    ' >/dev/null
  tries=0
  until phase="$(kctl -n dex get pod "$pod" -o jsonpath='{.status.phase}')" &&
    { [ "$phase" = Succeeded ] || [ "$phase" = Failed ]; }; do
    tries=$((tries + 1))
    [ "$tries" -lt 180 ] || fail "the Dex sign-in pod $pod did not finish"
    sleep 1
  done
  out="$(kctl -n dex logs "$pod")"
  kctl -n dex delete pod "$pod" --wait=false >/dev/null
  printf '%s\n' "$out" | grep -qx signed-in
}

# check_dex checks Dex's config holds the dex block of $cfg, and that its users
# and the default user sign in through the added redirect URI.
check_dex() {
  echo "cluster.sh: check Dex's config holds the dex block of kluster.yaml"
  config="$(kctl -n dex get secret dex -o jsonpath='{.data.config\.yaml}' | base64 -d)"
  for want in "$dex_redirect" http://localhost:8080/auth/callback smoke@example.test hashed@example.test admin@example.com; do
    printf '%s\n' "$config" | grep -qF "$want" || fail "Dex's config in Secret dex/dex does not hold $want"
  done

  echo "cluster.sh: check the static users sign in through the added redirect URI"
  dex_signs_in smoke@example.test smoke-password || fail "smoke@example.test, given by password, does not sign in to Dex"
  dex_signs_in hashed@example.test hashed-password || fail "hashed@example.test, given by hash, does not sign in to Dex"
  dex_signs_in admin@example.com password || fail "the default user admin@example.com does not sign in to Dex with its documented password"
  if dex_signs_in smoke@example.test wrong-password; then
    fail "Dex signed smoke@example.test in with a wrong password; the sign-in check proves nothing"
  fi
}

down() {
  echo "cluster.sh: kluster down --name $name"
  "$bin" down --name "$name" --yes
  name=""
}

up "kluster-it-$$-signet" --profile signet
down

# The second cluster's kluster.yaml: a dex block with one added redirect URI
# and two users, one given by password and one by a bcrypt hash of
# "hashed-password".
dex_redirect=https://app.example.test/auth/callback
dex_tries=0
cfg="$testhome/kluster.yaml"
cat >"$cfg" <<EOF
dex:
  redirect-uris:
    - $dex_redirect
  static-users:
    - email: smoke@example.test
      password: smoke-password
    - email: hashed@example.test
      hash: "\$2a\$10\$jknQDshvMZNFROH0rEghZ.BeaN2vUrzWOjIV3iNOC9V45OTP9ktGK"
EOF

name="kluster-it-$$-rabbitmq"
up_killed --config "$cfg" --profile spire --addon rabbitmq --addon dex
up "$name" --config "$cfg" --profile spire --addon rabbitmq --addon dex

check_dex

echo "cluster.sh: check kluster up refuses the complete cluster"
if out="$("$bin" up --config "$cfg" --profile spire --addon rabbitmq --addon dex --name "$name" 2>&1)"; then
  fail "kluster up did not refuse a complete cluster"
fi
case "$out" in
  *"already exists"*) ;;
  *) fail "kluster up did not say the complete cluster already exists: $out" ;;
esac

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
kctl -n rabbitmq exec rabbitmq-0 -- rabbitmqctl authenticate_user "$user" "$pass" >/dev/null || {
  kctl -n rabbitmq describe pod rabbitmq-0 >&2 || true
  fail "the credential in rabbitmq/rabbitmq-credentials does not authenticate against rabbitmq-0"
}

down
trap - EXIT INT TERM
rm -rf "$testhome"
echo "cluster.sh: pass"
