---
role: engineer
status: done
attempt: 1
---
Adds doc comments to the three undocumented DryRun methods (CreateLabel, CreatePR, CreateReview) in internal/effects/dryrun.go, each saying the effect is recorded and not sent to GitHub. Size S, risk low; the change is comments only.

## Open issues
- Many other DryRun methods in the same file also lack doc comments. The plan makes documenting them optional.
