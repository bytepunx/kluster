---
id: S-0012
type: story
nature: feature
title: Dex's static client and static users can be set in kluster.yaml, and the default user's bcrypt hash is valid
status: backlog
owner: alex
created: 2026-12-13T10:39:42Z
updated: 2026-12-13T10:39:42Z
transitions: []
tags: []
agent:
  harness: claude-code
---
# S-0012 Dex's static client and static users can be set in kluster.yaml, and the default user's bcrypt hash is valid

## Goal

Projects that use kluster's Dex add-on need to sign in from a browser on their own hosts. Today kluster-lib/addon/dex.go hard-codes the static client authstar's redirect URIs to `http://localhost:8080/auth/callback` and `http://localhost:3000/callback` (lines 38–40). kluster.yaml has no key to add more. The static user `admin@example.com` has the hash `$2a$10$2b2cU8CPhOTaGrs1HRQuAueS7JTT5ZHsHSzYxx5/XVBDNX5lWdD`. (line 46). That hash is 59 characters, so it is malformed, and nobody can sign in as that user. BroadKeep currently patches Secret dex after provisioning, and the next flai kluster up drops that patch.

## Acceptance criteria
- [ ] kluster.yaml takes extra redirect URIs for Dex's static client, and Dex's config includes them after flai kluster up
- [ ] kluster.yaml takes static users (email and either a bcrypt hash or a password kluster hashes), and Dex's config includes them
- [ ] The default static user's hash is a valid 60-character bcrypt hash of its documented password
- [ ] Running flai kluster up again keeps the settings
- [ ] Tests cover the generated Dex config with and without the new settings
- [ ] The kluster.yaml reference documents the new keys

## Tasks

## Notes

This comes from BroadKeep TH-0334 and S-0258 (issue I-0021), where you chose option A (fix it upstream) under D-0007. Once a kluster release ships these settings, BroadKeep's S-0258 raises KLUSTER_MIN_VERSION, declares its two callbacks and the `smoke@broadkeep.local` user in its own kluster.yaml, and removes dex_register_callbacks from scripts/lib-portcullis.sh.
