---
id: T-0025
type: task
nature: feature
title: Add scripts/seed-release-tags.sh to seed each component's release tag at v1.3.1
status: done
parent: S-0007
owner: alex
created: 2026-12-09T19:04:35Z
updated: 2026-12-09T19:05:43Z
transitions:
  - to: ready
    at: 2026-12-09T19:05:24Z
    by: agent-S-0007
  - to: in-progress
    at: 2026-12-09T19:05:24Z
    by: agent-S-0007
  - to: done
    at: 2026-12-09T19:05:43Z
    by: agent-S-0007
stream: S-0007
tags: [kluster, kluster-lib]
touches: [scripts/seed-release-tags.sh, scripts/README.md, Makefile]
usage:
  source: log
  seconds: 19
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 4
      output: 986
      cache_read: 257116
      cache_write: 5913
      cost: 0.1185
---
# T-0025 Add scripts/seed-release-tags.sh to seed each component's release tag at v1.3.1

## Work

Write `scripts/seed-release-tags.sh`, POSIX `sh` under `set -eu`. For `kluster` and `kluster-lib`, it creates an annotated tag `<name>/v1.3.1` on the commit the `v1.3.1` tag peels to (`6d7a87c`). The message names `v1.3.1` as the release-please release it continues.

- Read the commit with `git rev-parse 'v1.3.1^{commit}'`. Stop with a clear message when `v1.3.1` is missing, and say to run `git fetch --tags`.
- Leave a tag that is already on that commit alone. Refuse a tag that is on another commit, and never move or delete one.
- Push nothing. Print the `git push origin <tag> <tag>` command, because publishing is the operator's.
- Leave `rabbitmq-provisioner` out. It had no `vX.Y.Z` release of its own.

Add the script to `scripts/README.md` and a `seed-release-tags` target to the `Makefile` that calls it.

This task waits for no other task. The tasks that rewire the release tooling under TH-0014 build on it.

## Done when

- [ ] In a scratch clone (`git clone --local` to a temporary folder), running the script creates both tags on `6d7a87c`. Running it again changes nothing.
- [ ] In that clone, `flai release --pending --dry-run` plans `kluster` and `kluster-lib` from 1.3.1, not from 0.0.1. Its output is quoted in the story's narrative.
- [ ] The real tags in the main checkout are left alone. The operator runs the script there, as TH-0014 settles.
- [ ] `make help` lists `seed-release-tags`, and `flai check --strict` is clean.

## Notes
