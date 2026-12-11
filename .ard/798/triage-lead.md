---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found three functions in internal/servecmd that no test runs: RebuildState, Serve and buildReader. The fix is tests only, in a package that already has test files for the testable inner functions (rebuildState, serveLoops), so the engineer can plan it and no other triage role is needed.

## Routing
- triage:engineer: plan tests that call RebuildState and Serve by name and run buildReader. Both handlers are thin wrappers that pass real builders (buildReader, buildDeps). Each test should make them fail early and offline (for example a missing config or missing GitHub credentials), so no test makes network calls or real GitHub side effects.
- worker engineer: add the tests in internal/servecmd.

## Open issues
- If a handler cannot be reached offline without changing production code (for example a new test seam), the plan should keep that change minimal and say so. Tests must not depend on real credentials or the network.
