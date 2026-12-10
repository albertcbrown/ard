---
role: engineer
status: done
attempt: 1
---
Adds a job detail page to the command center: a job-facts interface in `internal/servecmd` backed by the state DB and the controller's clone, plus a job page and a read-only file view in `internal/ui`. The log is read only as the committed redacted copy, with "no redacted copy yet" when absent. The plan has seven steps and tests for redaction, untrusted text and golden frames. Size L, risk medium.

## Open issues
- Two points are left to the worker to settle by reading code: which clone ref holds the newest committed logs (the startup seed ref may be stale), and how a log file's timestamp maps to a job when one stage and role has several attempts.
- The plan also covers the page layout, key help and the `docs/proposal.md` update, since the repository has only this triage role.
