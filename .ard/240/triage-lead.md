---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Part C of limits-aware scheduling: a new notify loop that posts one pause and one resume comment per limits episode, plus a one-time warning when no usage signal arrives. Part B, which this depends on, appears to have landed (`internal/limits/policy.go` has `Book.Gate`), so the work can start. Only the engineer triage role exists, so it plans the whole change.

## Routing
- triage:engineer: implementation steps for the episode summary, the missed-reading counter, the new `internal/limits/notify` loop (modelled on `internal/scanner/stale`), `agentjob.PostOnceSince` next to the existing `PostOnce`, restart-safe once-per-episode posting, dry-run ledger output, and the docs updates; plus the test plan.
- worker engineer: Go code change with unit tests and doc edits.

## Open issues
- The scope includes a CLAUDE.md Layout line. CLAUDE.md is in `merge.protected_paths` (.ard/config.yaml), so the PR will wait for a human approval. The issue expects this.
- Adding a controller loop changes the loop count and the loop-order list that the servecmd tests check (noted in the #239 plan). The engineer plan should cover this. The new loop should not claim jobs.
- The new comments are user-visible output. No designer or product-manager role exists, so the comment wording rests with the engineer plan and the owner's review.
