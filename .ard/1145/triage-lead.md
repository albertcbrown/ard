---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found two test string literals in the closeout package that contain a raw zero-width space (U+200B). The fix is to write that character as an escape sequence in both test files. Test behaviour and production code stay the same, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the two literals to rewrite with the escape sequence and confirm that `make lint test` passes.
- worker engineer: small edit to two test files.

## Open issues
- Issue #1139 also changes a test file in internal/closeout (cause_test.go, a different file), so the two pull requests should not conflict. Issue #1146 reports the same rule in internal/committer and can be fixed the same way.
