---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is the data slice of the command center epic: cost figures by period (session, today, per role, per job, per issue), median-based ETAs for running, queued and paused work, and a fix to the issue/PR mapping in running-job rows. It touches the state usage queries and the snapshot package. The engineer plans it and the engineer worker implements it with fake-clock tests.

## Routing
- triage:engineer: implementation steps across internal/state (usage, spend queries) and internal/snapshot (RunningJob mapping, ETA and cost fields), plus the fake-clock median/ETA tests, the spend-totals test and the running-row mapping test.
- worker engineer: code change with unit tests. No other worker role exists.

## Open issues
- Only the engineer triage role exists, so no product, architecture or design section will be written. The slice changes data the user sees in the command center, so its display format follows the parent epic's requirements.
- The parent epic holds the full requirements and acceptance tests. The plan should keep this PR to the data slice and leave the screens to the sibling issues.
- No reviewer has a when: rule, so eng-review runs by default.
