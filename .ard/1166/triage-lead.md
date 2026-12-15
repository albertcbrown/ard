---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found that the exported `Init` handler in internal/initcmd has no test that calls it directly. The fix is a test-only change inside one package, so only the engineer needs to plan it.

## Routing
- triage:engineer: choose a test for `Init` that calls it by name and runs its branches without touching GitHub. The local (non-PR) path, or the PR path with a resolution step that fails early, should avoid network effects.
- worker engineer: add the test to internal/initcmd and run `make lint test`.

## Open issues
- The PR branch of `Init` resolves the repo, auth and real GitHub effects. The test should run `Init` through paths that need no network or credentials, for example the local path or an early error. It should not stub production code.
