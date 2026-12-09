#!/usr/bin/env sh
# Integration tests against real adapters, without Docker: builds kluster and
# resolves every chart and release manifest in versions.Catalog against its
# real upstream (Helm repository indexes and GitHub releases), in a throwaway
# HOME so the user's own chart-versions.yaml is untouched. Needs network.
# The full test against a real cluster is scripts/cluster.sh, the cluster
# tier, which runs in review.
set -eu
cd "$(dirname "$0")/.."

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT INT TERM
bin="$tmp/kluster"
echo "integration.sh: building kluster"
go build -o "$bin" ./kluster

echo "integration.sh: kluster charts update (sandboxed HOME)"
HOME="$tmp/home" XDG_CONFIG_HOME="$tmp/home/.config" "$bin" charts update
test -s "$tmp/home/.config/kluster/chart-versions.yaml" || {
  echo "integration.sh: charts update wrote no chart-versions.yaml" >&2; exit 1; }

echo "integration.sh: kluster charts list"
HOME="$tmp/home" XDG_CONFIG_HOME="$tmp/home/.config" "$bin" charts list > "$tmp/list.txt"
cat "$tmp/list.txt"
for addon in cert-manager spire traefik rabbitmq postgres clickhouse dex argocd prometheus grafana loki tempo rabbitmq-topology-operator; do
  grep -q "^$addon " "$tmp/list.txt" || { echo "integration.sh: no pinned version for $addon" >&2; exit 1; }
done
echo "integration.sh: pass"
