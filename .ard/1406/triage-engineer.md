---
role: engineer
status: done
attempt: 1
size: L
risk: medium
blocked_by: [{issue: 1405, kind: overlap, why: "both edit the closeout role-file parsing, the triage package and the same docs pages"}]
---
Adds a `workers.order` config key, a list form of the lead's worker choice, and a hand-off in which an earlier worker's close-out requests the next role on one branch and one PR. The plan has eight steps with tests on the GitHub fake. Size L, risk medium because it changes the label state machine and worker close-out.

## Open issues
- Expect merge overlap with #1405, #1407 and #1408 in closeout, triage and the docs pages.
- Adopting a worker order in this repository's own config stays a maintainer action.
