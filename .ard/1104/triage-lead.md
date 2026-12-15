---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported one staticcheck QF1001 quick-fix in a test in internal/config: a negated boolean expression that could be rewritten with De Morgan's law. This is a narrow change to one test file with no behaviour change, so only the engineer needs to plan it.

## Routing
- triage:engineer: decide whether to rewrite the expression or keep the negated form for readability (it lists the roles whose network override is off), and confirm the lint and test run.
- worker engineer: small test-only edit in internal/config/network_test.go.

## Open issues
- Sibling lint issues for other packages (QF1001 in ui, timefmt, servecmd, redact, committer, closeout, and QF1002 in internal/config) are open separately. #1109 also touches internal/config, so the two may conflict if they edit the same file.
