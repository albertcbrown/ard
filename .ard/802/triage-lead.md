---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reports three unexported helpers in internal/setupcmd that no test runs: confirm, openBrowser and operatorToken. This is a test-only change inside one package, so only the engineer needs to plan it.

## Routing
- triage:engineer: plan tests for the three helpers. Note that openBrowser launches a real process (open or xdg-open), so it may need a small injectable seam rather than a direct call in tests. operatorToken's gh fallback should be tested without calling the real gh CLI.
- worker engineer: add unit tests in internal/setupcmd. Any production change should be limited to test seams.

## Open issues
- openBrowser contains a windows branch, but the project does not support Windows (PRODUCT.md, Non-goals). The tests do not need to cover that branch. Removing it would be a separate decision for a maintainer.
