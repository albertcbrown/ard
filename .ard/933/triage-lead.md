---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found errcheck findings in internal/github, mostly unchecked Close, Fprint and Copy results in production and test files. The fix is narrow, stays in one package and changes no behaviour, so only the engineer plans it.

## Routing
- triage:engineer: decide how each unchecked return is handled (handle the error, or discard it explicitly where that is the idiom), and confirm that make lint test passes.
- worker engineer: mechanical code and test edits in internal/github.

## Open issues
- The open issue 904 also plans changes to internal/github/http_test.go, so whichever of the two lands second may need a rebase.
