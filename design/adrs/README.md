# Architecture Decision Records

One decision per file, numbered in order of acceptance. Never edit an accepted ADR except to set `superseded_by`, or its `topics` with `flai adr topics`. To change a decision, write a new ADR that supersedes it, then update the living design.

Record a new one with `flai adr new "<title>"`, or from the dashboard's ADRs page: the number, the file, and its front matter are made for you, from the sections in `0000-template.md`. From a story's worktree, `flai adr new --commit` also commits it on the story's branch and adds it to the story's touches.

The table below is generated from the ADR files by `flai adr index`, and written the same way by `flai adr new` and `flai adr accept`. Each row is one file's link, title, and status cell: its `status`, then the ADRs it supersedes, refines, and is superseded by. How much of an older ADR a newer one replaces is said in the newer one. Never edit the table by hand: `flai check` reports a table that differs from what the files render, and the next regeneration undoes the edit.

| ADR | Title | Status |
|-----|-------|--------|
| [0001](0001-k3d-is-the-primary-cluster-runtime-kind-the-ci-alternative.md) | k3d is the primary cluster runtime, kind the CI alternative | accepted |
| [0002](0002-kluster-lib-holds-all-automation-the-cli-is-a-thin-shell.md) | kluster-lib holds all automation, the CLI is a thin shell | accepted |
| [0003](0003-use-go-sdks-in-process-never-shell-out-for-core-operations.md) | Use Go SDKs in-process, never shell out for core operations | accepted |
| [0004](0004-profiles-compose-addons-installed-in-topological-order.md) | Profiles compose addons installed in topological order | accepted |
| [0005](0005-spire-registration-through-clusterspiffeid-with-real-svid-issuance.md) | SPIRE registration through ClusterSPIFFEID with real SVID issuance | accepted |
| [0006](0006-the-spire-profile-is-identity-only-the-signet-profile-installs-signet-from-its.md) | The spire profile is identity only, the signet profile installs Signet from its OCI chart | accepted |
| [0007](0007-single-node-local-only-with-a-deliberately-narrow-scope.md) | Single-node, local-only, with a deliberately narrow scope | accepted |
| [0008](0008-spire-is-installed-from-spiffe-s-hardened-charts-spire-crds-then-spire-pinned.md) | SPIRE is installed from SPIFFE's hardened charts, spire-crds then spire, pinned like every other chart | accepted, refines 0005 |
| [0009](0009-rabbitmq-is-a-shared-broker-independent-of-signet.md) | RabbitMQ is a shared broker independent of Signet | accepted, refines 0004 |
| [0010](0010-flai-release-owns-kluster-s-version-line-continuing-release-please-s-v1-tags-as.md) | flai release owns kluster's version line, continuing release-please's v1 tags as kluster/vX.Y.Z | accepted, superseded by 0011 |
| [0011](0011-flai-s-version-line-continues-from-v1-4-0-release-please-s-last-release.md) | flai's version line continues from v1.4.0, release-please's last release | accepted, supersedes 0010 |
| [0012](0012-kluster-keeps-a-cluster-s-progress-in-the-cluster-in-a-configmap-in-kube-system.md) | kluster keeps a cluster's progress in the cluster, in a ConfigMap in kube-system | accepted |
