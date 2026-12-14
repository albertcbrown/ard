---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported twelve unchecked error returns in one package, internal/jobexec, split between exec.go and its test file. Each fix is local: handle, log or explicitly discard the error. Users will see no change, so only the engineer needs to plan it.

## Routing
- triage:engineer: decide for each call site whether to handle, log or explicitly discard the error, keeping the existing behaviour in exec.go (deferred closes, the best-effort chmod walk, the stderr write), and make the test helpers fail loudly where a setup error would hide a problem.
- worker engineer: small code and test change in internal/jobexec, verified with the configured make lint test.

## Open issues
- In exec.go, the chmod walk and the deferred closes look like best-effort steps. If the fix makes them return errors, job execution could fail where it used to succeed. The plan should say whether each one is surfaced or deliberately ignored.
- Issues 976 and 977 are similar errcheck fixes in other packages. They do not touch the same files.
