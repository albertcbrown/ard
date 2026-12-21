---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A race in the triage close-out: the next loop is woken before the suggested Blocked by links are written, so with approval off the gate can start a worker too early. The fix reorders the close-out (links before the done label and the wake) and/or makes the gate and worker claim respect triage jobs still in close-out, plus tests and a proposal update. It is controller code within existing packages, so only the engineer triage role is needed.

## Routing
- triage:engineer: settle the ordering change in the close-out, the gate/claim check for closing triage jobs, the blocker source for the gate, and the fake-backed tests.
- worker engineer: Go change in the close-out and gate code with tests and a docs/proposal.md update.

## Open issues
- The issue offers two remedies (reorder the close-out, or make the gate refuse while a triage job is in the jobs table); the engineer's plan should say whether to do one or both.
- Live since require_approval was turned off, so workers may keep starting early until this lands.
