---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported one staticcheck quick-fix finding in the serve command. The selector names the embedded Globals field when it doesn't need to. Removing it is a one-line change in a single file with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the shortened selector compiles and that make lint test pass.
- worker engineer: one-line lint fix in internal/servecmd/serve.go.

## Open issues
- The scanner filed sibling QF1008 issues for other packages, for example 1135, 1136 and 1137. They touch different files, so they don't conflict with this one.
