---
role: engineer
status: done
attempt: 1
---
Plans a live, merged Log tab for view 3: the tail mechanism moves to a shared package and agent jobs write it, claude and kimi get a common display-line parser, and the UI merges, wraps, follows and trims. Size L, risk medium because the UI reads raw, unredacted output from the host-local tail file while a job runs.

## Open issues
- The tail mechanism from the scanner-log change has merged, so the plan moves it into a shared package instead of building a second copy.
- The `j/k` keys already move the issue list, so scrolling the Log tab may need a focus rule. The worker should record its choice in the PR.
- Stream-json lines carry no timestamps, so agent lines are timed by when the UI first sees them. Ordering against events is approximate at the two-second refresh.
- Finished agent logs have no host-side redacted marker, so the plan shows the committed copy and otherwise reports it as withheld or expired.
