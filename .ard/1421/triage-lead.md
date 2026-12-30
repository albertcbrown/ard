---
role: lead
status: done
attempt: 1
next: [triage:architect, triage:engineer]
worker: engineer
---
This fixes a concurrency bug inside the controller. Concurrent triage gate checks, the deps close-out hook and parallel reviewers all fetch into the same local refs, so git's ref lock makes some of those fetches fail. The fix adds a shared single-flight fetch helper in the git package, used by the triage gate, reaping and reviewer code. It also covers reads by SHA and a single retry when git reports a lock error. Because the helper is new and shared across packages, the architect settles its shape before the engineer writes the steps.

## Routing
- triage:architect: a new shared helper in internal/gitx that internal/servecmd (triage gate and reaping) and internal/reviewer will call. The architect needs to settle its coalescing key and window, how callers get the SHA back, and how the lock-error retry fits with the existing transient-error handling.
- triage:engineer: implementation steps and the test plan from the issue's acceptance list: N concurrent gate checks against a fake remote make one fetch, concurrent reviewer claims fetch a branch once, and a forced lock error is retried once.
- worker engineer: Go change in the controller, with concurrency tests.

## Open issues
- No product-manager, designer or documentation-planner role is requested. Users see no change in behaviour beyond fewer failure events and lower log levels.
- The serve.log check during a burst of 10 or more issues has to be done by hand after merge. The worker's tests cannot show it.
- I found no hard dependency on another open issue. Of the open plans, only those for #1393 and #1394 name internal/servecmd, and only as a whole package. The engineer should check for overlap with them.
