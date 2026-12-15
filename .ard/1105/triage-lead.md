---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported three staticcheck QF1001 suggestions in the redact package: two in source files and one in a test. Each fix rewrites a negated compound condition using De Morgan's law, with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the three rewrites in internal/redact and the test and lint commands that show behaviour is unchanged.
- worker engineer: small refactor in one package, checked by its existing tests.

## Open issues
- The redact package is on the path that redacts committed logs and must fail closed. A boolean rewrite there has to keep exactly the same truth table, so the existing redact tests must pass unchanged.
