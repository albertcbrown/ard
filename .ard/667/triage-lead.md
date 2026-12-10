---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This slice of the command-center work records the real timer deadline and backoff state for each loop in the scheduler, exposes them through the snapshot, and turns today's next-tick lines into countdowns. The change is limited to the controller scheduler, the snapshot and a small UI text change, so it goes to the engineer for planning and implementation.

## Routing
- triage:engineer: steps to record the deadline and backoff flag where the scheduler computes the wait, carry them through the snapshot for every loop, swap the existing next-tick lines for countdowns, and plan the fake-clock tests for countdown, wake reset and backoff after a tick error.
- worker engineer: Go change in internal/controller, internal/snapshot and internal/ui, plus updated golden files and unit tests.

## Open issues
- This is one slice of the parent command-center issue. The PR should stay within this slice and leave the new views to their own issues.
- Only the engineer triage role exists, so no product-manager, architect or designer section will be written. The user-visible change is small (countdown text in place of the existing next-tick lines) and the parent issue already holds the owner's decision.
