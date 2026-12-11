---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds a rule to the worker diff guard in internal/worker/guard.go so that added or modified files named like editor or sed backups are rejected with a hold reason, and updates the diff-guard paragraph in docs/proposal.md. The change stays within one package and follows how the guard already rejects symlinks and binaries, so the engineer can plan it alone. The requested line in the worker prompt is excluded from the agent's scope because that file is human-owned.

## Routing
- triage:engineer: implementation steps for the new reject in checkOne, the table test in internal/worker/unit_test.go (including the deleted-path and near-miss cases), and the docs/proposal.md step 5 update.
- worker engineer: Go change, unit tests and the proposal doc edit.

## Open issues
- The issue also asks for a line in .ard/workers/engineer/prompt.txt. That path is under .ard/workers/, which agents may not change and which is in merge.protected_paths. A maintainer must make that edit by hand. The worker must not touch it, and this part of the done-when list stays open until a human makes the edit.
- The rule changes guard behaviour that people can see: steps with such files are now held. This is the outcome the issue asks for. A path such as a test fixture named foo.orig would now be held as well, and the issue accepts that trade-off.
