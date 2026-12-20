---
role: engineer
status: done
attempt: 1
---
Adds Shipped, Waiting on you and Progress sections to the daily digest, built from the event log, job records and the issue mirror, with a 20-row cap, a test that no free text appears, and updates to the proposal and operations docs. Size L, risk low to medium.

## Open issues
- No timestamp is stored for "PR opened" or for entering the pending state. The plan uses the end of the job that opened the PR and the first triage job as proxies, with no migration. A maintainer who wants exact times needs a schema change.
- "Time waited" for waiting items is time since the issue's last update, because the mirror keeps no label-added time.
- The rollout metric "closed by an ard PR with no human code edits" is not recorded locally, so the plan leaves it out.
- Related open work #1253 also changes status issue reporting; conflicts should be small.
