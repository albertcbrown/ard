---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A scanner found two test gaps in the committer package: an exported credential-path check that no test calls by name, and a guard error's message method that no test executes. The fix is test-only and stays inside one package, so only the engineer needs to plan it.

## Routing
- triage:engineer: name the test cases for SecretShaped and a guard path that reads the guardReason error message.
- worker engineer: add unit tests in internal/committer; no production code change expected.

## Open issues
- Issues 1146 and 1134 also touch test files in internal/committer (lint fixes). The overlap is small, but the pull requests could conflict if they land together.
