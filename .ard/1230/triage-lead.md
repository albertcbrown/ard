---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Fixes the close-out write guard so that after a merger conflict round it stops counting files that changed only on main as worker writes. Paths the worker really changed are still checked as they are today. The change touches the close-out and worker packages, adds a log event and a docs note, so the engineer plans it and the engineer worker implements it.

## Routing
- triage:engineer: implementation steps for comparing against the merged main tip in the close-out guard, storing that tip on the job, the new log event, and the table-driven and worker tests.
- worker engineer: Go change in the close-out and worker packages, plus tests and the docs/proposal.md update.

## Open issues
- The fix changes the guard that decides which files the worker may write, so it is security-relevant. Reviewers should confirm that a real worker edit to a protected or role-owned path is still denied after a conflict round.
- Open issues 1228, 1229 and 1226 also plan edits to docs/proposal.md, so merges may conflict in that file.
