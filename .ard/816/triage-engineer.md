---
role: engineer
status: done
attempt: 1
---
Explicitly discards the results of the best-effort stderr writes and the deferred temp-directory removal in internal/configcmd/config.go, following the pattern already used elsewhere in the repo. Size S, risk low.

## Open issues
None.
