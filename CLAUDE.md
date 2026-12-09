# kluster

Disposable local Kubernetes clusters for testing Signet and AuthStar

This repository follows the system-flow standard. This file is the map. The norms are in `design/conventions/`; the design is in `design/system/`; the work is in `wip/`.

## Prime your session

Before any change, read in this order:

1. `design/conventions/README.md` and every file it lists, in its order. These are the rules you work by. Starting a story with `flai story start` (step 3) primes you with its pack; with a story already in progress, prime with `flai prime --story <id>` (or the `flai` MCP tool `prime`): within a size budget it prints the conventions the story's topics select and what the story names, whole, save a large file it names only by its path written out, which it briefs; and it briefs the design, tech, and ADRs its topics and links select. A brief is not the document: when one bears on the story, read the section that does, or the whole document, with the MCP tool `doc_get` and its heading (`flai doc show <path> --heading "<heading>"`) before relying on it or changing what it describes; `doc_search` (`flai doc search`) finds sections by their words. Without a story, `flai prime --cat` prints every convention whole.
2. `wip/agents/index.md`. If a stream is active, read its `## Current state` and `## Next steps`, run `git status`, reconcile, read its `## Open questions` (threads are mirrored there; `flai thread list` shows them all), and append a log entry. With the `flai` MCP server connected (`.mcp.json`), call `inbox` here and at the start of every turn, at every task transition, and before moving a story to review: it lists threads awaiting you, the ready stories in pull order, and what others changed since you last looked. Whenever you have no story of your own in progress, hold `wait_for_work` and do what it answers: it names the next story to pull as soon as one is ready and the WIP limit leaves room.
3. `wip/kanban/board.md`. If no stream is active, pull the top `ready` story in `order` within the WIP limit and start it with `flai story start S-nnnn` (or the `flai` MCP tool `story_start`), which moves it to `in-progress`, opens its narrative and worktree, primes, and answers the inbox in one call. Write its tasks if it has none, or review the planner's, then work in the worktree it prints and run `flai stream sync` at every task transition.

Precedence when rules conflict: an explicit instruction from the operator in this conversation, then the project additions below each convention's marker, then the convention baseline, then your own defaults. When the operator's instruction conflicts with a convention, follow the operator, record the conflict in the narrative's `## Decisions`, and raise it in `## Open questions` if it looks like the convention should change. When a convention seems wrong, propose the edit in `## Open questions` and keep following it until the operator or a template release changes it. Never deviate silently and never edit a baseline rule yourself.

## Layout

| Path | Purpose | You may |
|------|---------|---------|
| `design/conventions/` | How agents work here, one file per topic | Read what `flai prime` gives you every session. Add project rules below the marker only. |
| `design/adrs/` | Architecture decisions, one per file, immutable once accepted | Add a new ADR. Never edit an accepted one except to set `superseded_by` or its `topics` (`flai adr topics`). |
| `design/system/` | The living design, always current | Edit whenever a conversation resolves a new detail, direction, standard, or decision. |
| `design/tech/` | Every technology in use, its version, where, and why | Edit whenever a dependency is added, upgraded, or removed. |
| `design/issues/` | Recurring friction, defects, blockers, with counts and cost | Record occurrences; keep `summary.md` current. |
| `design/experiments/` | What each experiment found, one results document per `experiment` story | Write your experiment story's results document from `template.md` before review. |
| `design/analysis/` | What the analyzer found, one report per run, indexed in `README.md` | Read them. Only the analyzer writes here. |
| `design/digest/` | What past stories learned, one fact per file, `D-nnnn-<slug>.md`; `flai digest list` is its index | Read them. Write only with `flai digest`. |
| `design/components/` | Supporting files for components: one `*.examples.json` per component, its named sets of props | Keep the examples of a component you change in step with its props; `flai check` reports `components.examples`. |
| `design/workflows/` | What flai runs as data: `roles/`, one file per strategic role, from which flai generates its harness definition (ADR-0207) | Read them. Change a role through a story; `flai check` validates them. |
| `docs/<audience>/` | Outward-facing documentation per audience | Edit whenever user-facing behaviour changes. |
| `wip/kanban/` | Work items: `epics/`, `stories/`, `tasks/`, `board.md` | Create and transition items with `flai`. |
| `wip/agents/` | Your narrative, one file per story | Keep `## Current state` and `## Next steps` true. |
| `wip/archive/` | Finished items and narratives | Do not edit. `flai archive` moves things here. |
| `scripts/` | Purpose-named shell scripts behind the `Makefile` | Add a script rather than inlining a command sequence. |
| `system-flow.yaml` | Project manifest | Edit only `name`, `description`, `dashboard`. `flai subproject` adds, changes, and removes sub-projects. `flai` owns the rest. |

Do not create top-level folders beyond these and the sub-projects listed in `system-flow.yaml`.

## Work items

Epics span stories; stories are incremental deliverables; tasks are the pieces of a story. Every item has a nature (`feature`, `improvement`, `remediation`, `research`, `experiment`) and moves through `backlog`, `ready`, `in-progress`, `review`, `done`, or `cancelled`, with every transition timestamped. Use the CLI so front matter stays valid:

```bash
flai story new --epic E-0001 "Title"
flai task new --story S-0004 "Title"
flai move T-0021 in-progress
flai block T-0021 --reason "waiting on X"
flai check --strict
```

Schema: `design/system/work-hierarchy.md`. Policies and WIP limits: `wip/kanban/board.md` and `design/system/workflow.md`. Definitions of ready and done, narrative obligations, commits, and releases: `design/conventions/work-management.md` and `design/conventions/git.md`.

<!-- system-flow:end-of-baseline -->
<!-- Project-specific instructions go below this line. flai upgrade replaces only the section above it. -->

## kluster project context

kluster creates disposable, single-node Kubernetes clusters on a local machine for integration testing and inner-loop development. It is the main local test environment for **Signet** (SPIFFE-native config and secrets management) and **AuthStar** (authentication, authorization, and subscription management). The design is in [design/system/overview.md](design/system/overview.md), the decisions behind it are in [design/adrs/](design/adrs/README.md), its dependencies are in [design/tech/](design/tech/README.md), and the user guide is [docs/users/index.md](docs/users/index.md).

| Sub-project | Path | What it is |
|-------------|------|------------|
| `kluster-lib` | `kluster-lib/` | The Go automation library: providers, addons, profiles, orchestration, chart-version pinning. No CLI dependency. |
| `kluster` | `kluster/` | The thin Cobra CLI. It parses flags, builds a `ClusterConfig`, calls `kluster-lib`, and renders output. |
| `rabbitmq-provisioner` | `images/rabbitmq-provisioner/` | The Node image the `authstar` profile runs in-cluster to provision RabbitMQ credentials through Signet. |

### Signet vs. the `spire` profile: read this before touching either

**Signet** and **SPIRE** are different things that are easy to conflate, and kluster's profile names have historically made that worse:

- **SPIRE** is the SPIFFE workload identity runtime (server, agent, controller manager). It issues SVIDs and knows nothing about Signet.
- **Signet** is built on top of SPIRE. A workload presents its SVID to Signet, which maps the SPIFFE ID to an access policy that decides what config and secrets the workload receives.

The `spire` profile installs the identity layer only: cert-manager, SPIRE (server, agent, controller manager, CSI driver), and Traefik TLS. The `signet` profile requires `spire` and installs Signet itself from `oci://ghcr.io/bytepunx/charts/signet`, pre-seeded so it comes up unsealed. The `authstar` profile requires `signet`, adds RabbitMQ, Dex, Postgres, and ClickHouse, and deploys AuthStar's eight services. Its Postgres defaults to the `small` resources preset, overridable with `--postgres-preset`. Details: [design/system/profiles-and-addons.md](design/system/profiles-and-addons.md).

### Design constraints

1. **No automation logic in the CLI.** The CLI parses flags, builds a `ClusterConfig`, delegates to `kluster-lib`, and renders output. Period. ([ADR-0002](design/adrs/0002-kluster-lib-holds-all-automation-the-cli-is-a-thin-shell.md))
2. **No shelling out for core operations.** Cluster lifecycle uses the k3d and kind Go libraries. Helm installs use the Helm Go SDK via `go-helm-client`. Kubernetes resources use `client-go`. `kluster setup` is the one exception. ([ADR-0003](design/adrs/0003-use-go-sdks-in-process-never-shell-out-for-core-operations.md))
3. **Ordered addon installation.** Profiles declare addon dependencies explicitly, and the library resolves a deterministic install order by topological sort. Addons declare their own prerequisites. ([ADR-0004](design/adrs/0004-profiles-compose-addons-installed-in-topological-order.md))
4. **SPIRE is not optional for Signet.** The `spire` profile always installs SPIRE with the SPIRE Controller Manager. Registration entries are `ClusterSPIFFEID` CRDs, not `spire-server entry create` calls, to mirror production. ([ADR-0005](design/adrs/0005-spire-registration-through-clusterspiffeid-with-real-svid-issuance.md))
5. **SVID issuance must be real and tested.** Workload attestation uses Kubernetes Service Account Tokens, and the `spire` profile proves issuance end to end with a probe pod. Nothing is mocked. ([ADR-0005](design/adrs/0005-spire-registration-through-clusterspiffeid-with-real-svid-issuance.md))

### CLI command surface

```bash
kluster setup
kluster up --profile spire --name dev-spire
kluster up --profile signet --name dev-signet
kluster up --profile authstar --addon observability --name dev-authstar
kluster use dev-signet
kluster status
kluster kubeconfig --name dev-signet
kluster charts list
kluster down --name dev-authstar
```

### Out of scope for now

OPA/Gatekeeper or Kyverno, multi-node clusters, service mesh, MetalLB or load-balancer emulation, and production deployment tooling. See [ADR-0007](design/adrs/0007-single-node-local-only-with-a-deliberately-narrow-scope.md).
