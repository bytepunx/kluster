# kluster

kluster provisions disposable, fully-configured Kubernetes clusters for integration testing and inner-loop development. It is the primary local testing substrate for [Signet](https://github.com/bytepunx/signet) and [AuthStar](https://github.com/bytepunx/authstar).

Rather than shipping raw Helm values and install scripts, kluster provides named **profiles** that install and configure an opinionated, ready-to-use cluster in a single command:

```text
kluster up --profile spire --name dev-spire
```

Two cluster runtimes are supported:

| Provider | Flag | Best for |
|---|---|---|
| k3d (default) | `--provider k3d` | Local development — fast, lightweight, Docker-based |
| kind | `--provider kind` | CI pipelines — standard upstream Kubernetes |

Both providers are embedded as Go libraries. No runtime binaries need to be pre-installed beyond Docker.

---

## Prerequisites

- **Docker** — required by both providers

That's it. Cluster lifecycle and addon installation use the k3d/kind and Helm Go SDKs directly and never shell out. (The optional `kluster setup` helper below is the one exception — it shells out to check/install prerequisites like `kubectl`.) Run `kluster setup` to verify your environment.

---

## Installation

**One-liner (macOS and Linux):**

```bash
curl -fsSL https://raw.githubusercontent.com/bytepunx/kluster/main/install.sh | bash
```

The script detects your platform, downloads the correct binary from the latest release, verifies its checksum, installs it to `/usr/local/bin`, and warns you if that directory is not in your `PATH`.

Every release binary also carries a [build provenance attestation](https://github.com/bytepunx/kluster/attestations), verifiable independently of the checksum:

```bash
gh attestation verify dist/kluster-<os>-<arch> -R bytepunx/kluster
```

**From source:**

```bash
git clone https://github.com/bytepunx/kluster
cd kluster
make install       # go install ./kluster → $GOPATH/bin/kluster
```

**Verify prerequisites:**

```bash
kluster setup
```

---

## Quick start

```bash
kluster up --profile spire --name dev-spire   # SPIFFE/SPIRE workload identity
kluster use dev-spire                           # point kubectl at it
kluster status
kluster down --name dev-spire
```

`--profile signet` adds Signet, and `--profile authstar` adds AuthStar and its dependencies, with Postgres on the `small` resources preset unless `--postgres-preset` says otherwise. `--provider kind` runs upstream Kubernetes for CI.

---

## Documentation

| Read | For |
|---|---|
| [Users guide](docs/users/index.md) | Profiles, addons, `kluster.yaml`, CI with kind, default credentials, every command and flag |
| [Contributors guide](docs/contributors/index.md) | Building, testing, and releasing kluster |
| [System design](design/system/overview.md) | How kluster works inside |
| [Decisions](design/adrs/README.md) | Why it works that way |
