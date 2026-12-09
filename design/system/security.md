---
title: Security posture
updated: 2026-12-09
status: active
topics: [kluster, kluster-lib]
---

# Security posture

kluster is a local development and CI tool. Two surfaces are graded differently:

| Surface | Standard |
|---------|----------|
| Inside the cluster | Deliberately weak development credentials and settings are acceptable **if they are documented and not reachable from beyond the machine** |
| The host | Files, `PATH`, `sudo`, shared temporary directories, and listening sockets are real attack surface and are hardened |

## Host protections

| Protection | Where |
|------------|-------|
| The k3d API server binds to `127.0.0.1`, not k3d's default `0.0.0.0` | `kluster-lib/provider/k3d.go` |
| Helm's repository file (`kluster/helm-repos.yaml` under the user config directory) and chart cache (`kluster/helm-cache` under the user cache directory, mode `0700`) are per-user, not in shared temp | `kluster-lib/addon/addon.go` |
| `kluster setup` downloads `kubectl` into a private temporary directory and verifies its published SHA-256 before installing it | `kluster/cmd/setup.go` |
| `install.sh` refuses to install when the checksum cannot be verified | `install.sh` |
| Kubeconfig files are written `0600`, and merges write a temporary file and rename it into place | `kluster/cmd/kubeconfig.go`, `kluster/cmd/use.go` |
| `chart-versions.yaml` is written `0600` in a `0700` directory | `kluster-lib/versions/` |
| `kluster down` asks for confirmation when the cluster name came from `./kluster.yaml`, so a cloned repository cannot steer it at another cluster | `kluster/cmd/down.go` |
| Release binaries carry build provenance attestations; CI runs govulncheck and Dependabot | `.github/workflows/` |

The kind provider's host inotify change is the one deliberate host modification. It is printed when it happens and documented in [providers.md](providers.md).

## Accepted in-cluster posture

These are deliberate and documented for users in [docs/users/index.md](../../docs/users/index.md#default-credentials-dev-only):

- Fixed well-known credentials for Grafana, Dex, and ArgoCD. Every Service is `ClusterIP`, so they are reachable only through the user's own kubeconfig.
- The `spire` profile's catch-all `ClusterSPIFFEID` issues an SVID to every workload outside kluster's infrastructure namespaces.
- Signet's CockroachDB runs single-node and insecure, and its audit-chain key travels in Helm values. The master key never does: it is created directly as a Secret.
- AuthStar's operator tokens are written to a local file under the user config directory.

## Reviewed and acceptable

- Signet's master key comes from `crypto/rand` and is never overwritten.
- ArgoCD's admin password is bcrypt-hashed at install time.
- Server-side apply uses field manager `kluster` with `Force: true`, right for a tool that owns these resources.
- A failed k3d create rolls back with `ClusterDelete`.

A full security and documentation review of 2026-07-03 found 16 security and 10 documentation items. All were resolved by 2026-07-05; the review is in git history at `design/security-review.md`, last present at commit `3108569`.
