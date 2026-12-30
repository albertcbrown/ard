---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A bug fix in the serve command's wiring: the status-summary loop captures the snapshot taker before serve creates it, so every tick panics. The fix stays inside internal/servecmd (late binding plus a nil guard, and a check of the other loops for the same ordering mistake) with new tests, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the wiring order in serve, choose late binding or reordering, audit the other loops registerLoops builds, and plan the wiring-order test and the nil-taker skip test.
- worker engineer: code change in internal/servecmd with unit tests.

## Open issues
- The deployment checks (no summary loop errors in the serve log, and the summary section showing up in the status issue) can only be confirmed by a maintainer after the fix is deployed.
