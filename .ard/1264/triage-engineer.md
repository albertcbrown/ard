---
role: engineer
status: done
attempt: 1
---
Kept the existing plan after re-checking it against current main: the symbols it names still exist and no `internal/starterdrift` package exists yet. It adds a read-only starter drift check in a new package and reports it from `ard serve`, `ard setup` and `ard config check`, with proposal docs updated. Size L, risk low to medium because the lock code moves out of `internal/initcmd`.

## Open issues
- `internal/initcmd` already imports `internal/setupcmd`, so the classifier lives in a new package rather than in `initcmd`; aliases stay behind in `initcmd`.
- The issue does not say how the setup row looks when drift is found. The plan adds an `info` row status that does not affect the exit code; a maintainer may prefer other wording.
- "Enabled role" is taken to mean a role the resolved config loads, since the config has no enabled flag.
- Issue 1265 (command center notice) will read the in-memory result through `driftWatch.Latest()`.
