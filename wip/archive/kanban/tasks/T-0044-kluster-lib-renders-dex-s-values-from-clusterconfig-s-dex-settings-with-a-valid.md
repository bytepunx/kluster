---
id: T-0044
type: task
nature: feature
title: kluster-lib renders Dex's values from ClusterConfig's Dex settings, with a valid default hash
status: done
parent: S-0012
owner: alex
created: 2026-12-13T10:40:42Z
updated: 2026-12-13T11:08:03Z
transitions:
  - to: ready
    at: 2026-12-13T11:04:59Z
    by: agent-S-0012
  - to: in-progress
    at: 2026-12-13T11:04:59Z
    by: agent-S-0012
  - to: done
    at: 2026-12-13T11:08:03Z
    by: agent-S-0012
stream: S-0012
tags: [kluster-lib, dex]
touches: [kluster-lib/provider/provider.go, kluster-lib/addon/dex.go, kluster-lib/addon/dex_test.go]
usage:
  source: log
  seconds: 184
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 26
      output: 7567
      cache_read: 1617323
      cache_write: 32133
      cost: 0.7114
---
# T-0044 kluster-lib renders Dex's values from ClusterConfig's Dex settings, with a valid default hash

## Work

Waits for nothing: it sets the shape the other tasks read.

- Add a Dex block to `provider.ClusterConfig`: extra redirect URIs for the static client `authstar`, and static users, each an email, either a bcrypt hash or a password, and an optional username and user ID.
- Extend `ClusterConfig.Validate` so it refuses a user with neither or both of hash and password, a hash that is not a 60-character bcrypt hash, a duplicate email, and a redirect URI that does not parse as an absolute URL.
- Replace the `dexValues` constant in `kluster-lib/addon/dex.go` with a function that builds the values from the config by marshalling Go structs, not by string templating. Keep the two default redirect URIs and the default user, and append the configured ones.
- Hash a configured password with `golang.org/x/crypto/bcrypt`, already a dependency. Derive a missing user ID deterministically from the email, so the same file gives the same user ID on every run.
- Replace the default user's malformed 59-character hash with a valid bcrypt hash of `password`, the password `docs/users/index.md` documents.
- Add `kluster-lib/addon/dex_test.go`: the values with no Dex settings, with extra redirect URIs, with a user given by hash, and with a user given by password, which the test checks with `bcrypt.CompareHashAndPassword`. Check the default hash matches `password` the same way.

## Done when

- `go test ./...` in `kluster-lib` passes, with the new tests in `kluster-lib/addon/dex_test.go`.
- The default static user's hash is 60 characters and matches `password`.
- With no Dex settings, the rendered values hold the same client, URIs, and user as before, with the hash fixed.

## Notes
