---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is a bug fix in the mirror and the triage gate. When a blocker link is removed on GitHub, the issue's update time does not change, so the gate never sees the removal. The engineer plans a rate-limited refresh of blocker edges that runs off the tick, with a test that uses the GitHub fake. Only the engineer triage role exists in this repository, so no other role is routed.

## Routing
- triage:engineer: choose between a refresh during the gate's existing live re-read and a slow timer over waiting issues. Then write the steps for the mirror, the gate and the GitHub fake test, plus the matching update to the mirror paragraph in docs/proposal.md.
- worker engineer: code change in internal/mirror and the triage gate, with tests and the proposal doc update. Must pass `make lint test`.

## Open issues
- Open issue #1269 overlaps this one. Its plan names internal/mirror, internal/triage, internal/github/fake/fake.go and docs/proposal.md. The issue marks #1269 as out of scope, so this one is not blocked, but the two pull requests may conflict if they land close together.
- The refresh must not add a GitHub call to the triage tick itself (decisions #1110 and #1172).
