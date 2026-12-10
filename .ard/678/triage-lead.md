---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported two unchecked deferred Close calls in internal/committer: one on a read-only file in request.go and one on a dry-run effects handle in init_test.go. Both fixes are small, local and change no behaviour, so only the engineer needs to plan them.

## Routing
- triage:engineer: choose how to handle each Close error (for example, an explicit discard on the read-only file, or a t.Cleanup that reports the error in the test) and confirm that make lint test passes.
- worker engineer: small code and test edit in one package.

## Open issues
None.
