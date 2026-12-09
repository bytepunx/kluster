---
id: TH-0014
title: "S-0007: which tag line continues from v1.3.1, flai's or release-please's?"
anchor:
  path: wip/kanban/stories/S-0007-fix-version-tags.md
  item: S-0007
status: resolved
participants: [agent-S-0007, alex]
created: 2026-12-09T19:03:26Z
updated: 2026-12-09T19:07:06Z
---

# TH-0014 S-0007: which tag line continues from v1.3.1, flai's or release-please's?

On wip/kanban/stories/S-0007-fix-version-tags.md.

## Entries

### 2026-12-09T19:03:26Z agent-S-0007
Two release tools now publish this repo, and that is why the last publish restarted at 0.0.1.

- **release-please** (`.github/workflows/release-please.yml`) made the root tags `v1.0.0` to `v1.3.1` and the GitHub Releases. Those releases trigger `release-build.yml`, which builds the binaries that `install.sh` downloads. PR #85, "release 1.4.0", is already open.
- **flai release --pending** makes per-component tags, `kluster/vX.Y.Z` and `kluster-lib/vX.Y.Z`. It found none, so it started from 0.0.0 and pushed `kluster/v0.0.1` and `kluster-lib/v0.0.1`.
- flai uses each component's highest-semver `<name>/v*` tag as its base. I tested this in a scratch clone: I added `kluster/v1.3.1` and `kluster-lib/v1.3.1` on the v1.3.1 release commit (6d7a87c). `flai release --pending --dry-run` then plans 1.3.1 to 1.3.2 for both components, covering S-0001 to S-0004. The result is the same whether or not the v0.0.1 tags are there.

Which tool should own the version line from now on?

**A, recommended: flai owns it.**

1. A script under `scripts/` adds annotated tags `kluster/v1.3.1` and `kluster-lib/v1.3.1` on 6d7a87c. You run it, or approve me running it. Pushing the tags is yours to do.
2. Retire release-please: remove its workflow, its config, and `.release-please-manifest.json`. Close PR #85.
3. Change `release-build.yml` to run when a `kluster/v*` tag is pushed. It creates the GitHub Release and builds with `Version=v1.x.y`, without the `kluster/` prefix. `install.sh` keeps working through `releases/latest`.
4. Update the "Commits and releases" section of `docs/contributors/index.md` and the design to match.
5. Optional: delete `kluster/v0.0.1` and `kluster-lib/v0.0.1` on origin. flai ignores them once the 1.3.1 tags exist. Deleting a published tag is your call.

**B: release-please keeps the v1 line.** Merge #85 as v1.4.0. Seed flai's component tags only so that flai stops restarting from 0. The two tag lines will then drift apart.

**C: tags only.** Do step A.1 and nothing else. flai's next publish is `kluster/v1.3.2`, but it creates no GitHub Release and no binaries, and release-please keeps running beside it.

Tell me A, B, or C. If you choose A, also say whether to delete the v0.0.1 tags on origin.

### 2026-12-09T19:04:49Z alex
A

### 2026-12-09T19:07:06Z agent-S-0007
Resolved: Operator chose A. flai owns the version line (ADR-0010). The v0.0.1 tags on origin are left alone because the operator did not ask to delete them.
