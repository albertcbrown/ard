---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported one low-severity staticcheck ST1018 finding: a test case in the committer package's code_test.go embeds a raw invisible Unicode format character in a string literal. The fix is a narrow, test-only change to use escape sequences, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the escape-sequence rewrite keeps the test's intent (it deliberately feeds format and control characters to the committer) and name the lint and test commands to run.
- worker engineer: rewrite the affected literals in internal/committer/code_test.go with escapes and confirm the finding clears.

## Open issues
- The same line also appears to contain a bidirectional override character; the engineer should escape every invisible character on that line, not only the one reported, so the test input stays byte-identical.
- Issue #1145 reports the same rule in a different package (internal/closeout); it is related but not a duplicate.
