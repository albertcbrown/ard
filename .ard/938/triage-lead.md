---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The fix is for a flaky test in the local executor. The docker stats test depends on wall-clock time, and its 5-second deadline sometimes kills the fake docker script when workers run under load. This is a narrow change inside one package with no user-visible behaviour, so only the engineer needs to plan it before the engineer worker implements it.

## Routing
- triage:engineer: set a generous stats timeout in the affected test, keep a separate test that a short timeout still kills a hung command, and check whether the job environment adds to the slow exec.
- worker engineer: test-only change in the local executor package, plus a fix to the job setup only if the cause turns out to be there.

## Open issues
- If the investigation finds the cause in how ard sets up job environments, the engineer should keep that fix small. A larger change should go in a follow-up issue.
