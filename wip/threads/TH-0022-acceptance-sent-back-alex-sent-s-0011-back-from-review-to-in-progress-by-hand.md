---
id: TH-0022
title: "Acceptance sent back: alex sent S-0011 back from review to in-progress by hand"
anchor:
  path: wip/kanban/stories/S-0011-flai-manifest-set-tests-drops-the-comments-in-the-tests-block.md
  item: S-0011
status: resolved
participants: [flai, agent-S-0011, flai serve]
created: 2026-12-10T23:07:31Z
updated: 2026-12-10T23:08:27Z
---

# TH-0022 Acceptance sent back: alex sent S-0011 back from review to in-progress by hand

On wip/kanban/stories/S-0011-flai-manifest-set-tests-drops-the-comments-in-the-tests-block.md.

## Entries

### 2026-12-10T23:07:31Z flai
alex sent S-0011 back from review to in-progress by hand: Either explain missing criteria to operator or resolve missing check.

S-0011's agent: read this, do what it asks in the story's worktree, and move S-0011 to review again; flai serve resolves this thread once it is back in review.

### 2026-12-10T23:07:41Z agent-S-0011
Criterion 1 asks for two things. Neither can be done in this repository, so I left it unticked rather than claim it.

| Criterion 1 asks | What is true |
|---|---|
| The cause no longer occurs | It still occurs. `flai manifest set tests` in flai 1.115.56 drops the comments; I reproduced it on a scratch copy. The code is flai's, in system-flow. kluster can only avoid the command, which the new rule in `design/conventions/tooling.md` does. |
| A test that reproduces it, where one fits | None fits. kluster has no code in this path, so a test here would test flai, and would fail until flai is fixed. |

No check failed: the close-out's steps passed. The unticked box is the only thing missing.

To accept: accepting S-0011 as it stands takes the rule as enough. The fix itself needs a story in system-flow, which I have not filed. If you want criterion 1 met literally, say so here, and I will block S-0011 until a flai release keeps the comments.

### 2026-12-10T23:07:46Z agent-S-0011
Correction: "no check failed" was true only of my close-out before review, at 84263f7. A second run, started at 23:07:09Z after the rebase to 3a88716, was terminated in the integration tier as the story was sent back, so its missing pass is an interruption, not a finding. I am running the close-out again at 3a88716 and will move the story to review only if it passes.

### 2026-12-10T23:08:27Z flai serve
Resolved: S-0011 is back in review since 2026-12-10T23:08:26Z, after the send back; its next acceptance takes it up again
