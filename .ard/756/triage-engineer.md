---
role: engineer
status: done
attempt: 1
---
Adds a `BlockedBy` call to the GitHub client and fake, a start-gate check in the triage fan-in, and a release step in the approvals watch that re-plans and clears the old approval. It also adds the `ard:waiting` label, UI and digest display, and doc updates. The plan has 13 ordered steps with table tests on the fake and no network inputs. Size L, risk medium.

## Open issues
- The worker should confirm whether the issue timeline exposes the actor of a dependency being added. If it doesn't, the plan honours the dependency and documents the gap, as the issue allows.
- A comment-update call may not exist in the Writer interface yet; step 7 says to add it if needed, which grows the change.
- The change may pass about 2,000 changed lines, so a maintainer could split it into a client part and a gate and UI part.
