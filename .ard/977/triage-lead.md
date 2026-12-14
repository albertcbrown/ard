---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported unchecked error returns in two files of the init command package: deferred closes, temporary-file cleanup and writes to stdout or stderr. The fix is narrow and stays inside one package, so it needs only an engineering plan and the engineer worker.

## Routing
- triage:engineer: pick the handling for each case (propagate close errors where a write is involved, discard cleanup and console-write errors explicitly) and set the test run.
- worker engineer: code change in the init command package, checked with the configured lint and test targets.

## Open issues
- Sibling lint issues 976 and 978 cover the same check in other packages. Handling them the same way would keep the code base consistent.
- The fix should not change the command's output or exit behaviour. If it does, a maintainer should check the plan.
