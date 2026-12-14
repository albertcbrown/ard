---
role: engineer
status: done
attempt: 1
---
Refreshed the plan against main: the new mirror package, leader-only poller with delta polls and 30-minute resync, the command center moved onto it, the loading state and coloured "as of" stamps. All symbols the plan names still exist, and the delete/transfer error handling is now pinned to the client's real errors. Size L, risk medium.

## Open issues
- The scheduler clamps every loop to 1 minute, so the plan adds an optional per-loop floor interface for the 5 s mirror floor.
- The config package has no deprecation-warning pattern; the worker must choose how `intervals.issues` warns without failing the load.
- The client maps both 404 and 410 to the not-found error, so a deleted issue is detected through that error and a transfer through a 301 HTTP error.
- Other open issues edit `docs/proposal.md`, `internal/ui` and `internal/servecmd/snapshot.go`; expect rebase conflicts, and goldens may approach the large-change warning.
