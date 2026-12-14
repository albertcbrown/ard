---
role: engineer
status: done
attempt: 1
---
Re-checked the existing plan against current main: the new mirror package, leader-only poller with delta polls and 30-minute resync, the command center moved onto it, the loading state and coloured "as of" stamps. The symbols it names still exist and only a line number moved. Size L, risk medium.

## Open issues
- The scheduler clamps every loop to 1 minute, so the plan adds an optional per-loop floor interface for the 5 s mirror floor.
- The config package has no deprecation-warning pattern; the worker must choose how `intervals.issues` warns without failing the load.
- A deleted issue is detected through the client's not-found error and a transfer through a 301 HTTP error; no new sentinel is needed.
- Other open issues edit `docs/proposal.md`, `internal/ui` and `internal/servecmd/snapshot.go`; expect rebase conflicts, and goldens may approach the large-change warning.
