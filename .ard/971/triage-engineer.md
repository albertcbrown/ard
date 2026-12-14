---
role: engineer
status: done
attempt: 1
---
Plans a new in-memory mirror package with a leader-only poller (delta polls, fixed window with 60 s overlap, 30-minute resync with delete and transfer detection), moves the command center onto it, and adds the loading state and coloured "as of" stamps. The plan has ten steps with tests against the fake and goldens. Size L, risk medium.

## Open issues
- The scheduler clamps every loop to a 1-minute floor, but the mirror needs a 5 s floor, so the plan adds a small optional per-loop floor interface in the controller.
- The config package has no deprecation-warning pattern yet; the worker must pick how `intervals.issues` warns without failing the load.
- The existing config check requires every interval to be at least 1 minute, so `intervals.mirror` needs its own 5 s check.
- How the client reports a deleted (410) or transferred (301) issue must be confirmed in code; a sentinel error may need adding.
- Many open issues edit `docs/proposal.md`, `internal/ui` and `internal/servecmd/snapshot.go`; expect rebase conflicts. The change may approach the large-change warning threshold because of goldens.
