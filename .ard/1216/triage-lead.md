---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported one low-severity unused finding in a workspace package test file. The fake git runner there embeds a no-op runner but overrides every method itself, so the embedded field is dead. The fix is a narrow, test-only cleanup that only needs the engineer's plan.

## Routing
- triage:engineer: confirm the embedded no-op runner can be dropped (or otherwise made used) without breaking the build or the other test file that defines it, and name the lint and test run.
- worker engineer: small test-file edit in internal/executor/workspace.

## Open issues
- The no-op runner type is defined in remove_test.go and also used there directly, so the definition should stay; only the embedding in prepare_test.go is unused.
- Sibling lint issues (1217 to 1221) cover other packages and do not overlap this file.
