---
title: Providers
updated: 2026-12-09
status: active
topics: [kluster-lib]
---

# Providers

A provider creates, lists, and deletes clusters and hands back their kubeconfig. The choice between them is [ADR-0001](../adrs/0001-k3d-is-the-primary-cluster-runtime-kind-the-ci-alternative.md).

```go
type Provider interface {
    Create(ctx context.Context, cfg ClusterConfig) error
    Delete(ctx context.Context, name string) error
    List(ctx context.Context) ([]ClusterInfo, error)
    Kubeconfig(ctx context.Context, name string) ([]byte, error)
    RESTConfig(ctx context.Context, name string) (*rest.Config, error)
}
```

`ClusterConfig` carries `Name`, `K3sVersion`, `TrustDomain` (default `dev.cluster.local`, through `TrustDomainOrDefault`), `Profiles`, and `Addons`.

## k3d

`kluster-lib/provider/k3d.go`, the default, selected by `--provider k3d`.

Create:

1. Build a `k3dconf.SimpleConfig` (v1alpha5): the name, the image `docker.io/rancher/k3s:<version>`, one server, and wait with a five-minute timeout.
2. `config.ProcessSimpleConfig`, then `config.TransformSimpleToClusterConfig`, then `config.ProcessClusterConfig`, then `config.ValidateClusterConfig` against the Docker runtime.
3. `k3dclient.ClusterRun` creates the containers and waits for the server.
4. Any failure after node creation starts rolls back with `ClusterDelete`.

| Detail | Behaviour |
|--------|-----------|
| k3s version | `k3dversion.K3sVersion`, fixed in the k3d module at build time, unless `ClusterConfig.K3sVersion` overrides it |
| Logging | k3d's package-global logrus logger is set to `WarnLevel` at init so its output does not mix with the CLI's |
| Kubeconfig | `KubeconfigGet` reads it from the server container, `clientcmd.Write` serialises it, and `RESTConfig` parses those bytes |
| Context name | `k3d-<name>` |

## kind

`kluster-lib/provider/kind.go`, selected by `--provider kind`, for CI with upstream Kubernetes. The container runtime (Docker, Podman, nerdctl) is auto-detected.

| Detail | Behaviour |
|--------|-----------|
| Node image | A plain Kubernetes version such as `v1.32.0` becomes `kindest/node:v1.32.0`; a k3s version (containing `+k3s`) is ignored and kind's default image is used |
| inotify limits | On create, kluster runs `sysctl` in the node container to set `fs.inotify.max_user_instances=512` and `fs.inotify.max_user_watches=524288`. kind nodes share the host kernel, so this changes the **host** until reboot. `kluster down` does not revert it. A notice is printed on stderr. Best effort: errors are ignored. |
| Age | Read from the control-plane container's creation time through the Docker API |

Every command for one cluster must use the provider that created it.
