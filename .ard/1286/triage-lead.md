---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found two thin delegating methods on the local executor, the work-entry listing and removal methods in internal/executor/local/local.go, that no test in that package calls. The fix only adds tests and changes no behaviour or interfaces, so it needs just an engineer plan and the engineer worker.

## Routing
- triage:engineer: plan a test in internal/executor/local that lists work entries through the local executor and removes one, so both methods are called by name and run.
- worker engineer: add the test and run the configured test and lint targets.

## Open issues
- Issues 1288 and 1289 cover the workspace package these methods delegate to. Tests written for those issues won't close this one, because the scanner wants these two methods called by name in this package. The plans may still share fixtures.
