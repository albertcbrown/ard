---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found thirteen unchecked error returns in the internal/worker package, all from Close and os.RemoveAll calls in source and test files. It is a narrow cleanup inside one package with no change to behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: decide for each call whether to handle, log or explicitly discard the error, and set the lint and test run.
- worker engineer: small code change in internal/worker with the existing tests.

## Open issues
- Issue 1071 (ineffassign findings in internal/worker) may edit the same files, so the two pull requests could conflict. They do not block each other.
