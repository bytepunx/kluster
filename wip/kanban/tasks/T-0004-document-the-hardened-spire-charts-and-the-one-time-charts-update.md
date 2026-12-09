---
id: T-0004
type: task
nature: remediation
title: Document the hardened SPIRE charts and the one-time charts update
status: backlog
parent: S-0003
owner: alex
created: 2026-12-09T16:36:08Z
updated: 2026-12-09T16:36:08Z
transitions: []
stream: S-0003
tags: [kluster-lib]
touches: [design/system/profiles-and-addons.md, design/tech/helm-charts.md, docs/users/index.md]
after: [T-0003]
---
# T-0004 Document the hardened SPIRE charts and the one-time charts update

## Work

- `design/system/profiles-and-addons.md`: in the Addons table and the `spire` addon section, name `https://spiffe.github.io/helm-charts-hardened/` and the two releases, `spire-crds` then `spire`; give the Workload API socket path T-0003 observed; say in the `signet` section whether the two socket overrides are still needed. Bump `updated`.
- `design/tech/helm-charts.md`: replace the `spire` row with the hardened repository and both charts. Bump `updated`.
- `docs/users/index.md`: say that a user who ran kluster before this change runs `kluster charts update` once, because the old pin file holds `spire: 0.13.0` from the retired repository.

Waits for T-0003: the docs give the socket path and overrides that T-0003 confirms on a real cluster.

## Done when

- The three documents name the hardened repository and the `spire-crds` and `spire` charts.
- The socket path in `profiles-and-addons.md` is the one T-0003's Notes record.
- `docs/users/index.md` tells upgrading users to run `kluster charts update` once.
- The markdown lint passes on the three files.

## Notes
