---
role: engineer
status: done
attempt: 1
---
Adds a read-only starter drift check in a new `internal/starterdrift` package and reports it from `ard serve` (a `starter.drift` event), `ard setup` and `ard config check`, with proposal docs updated. The plan has nine steps and tests for each state, the version guard and the severity rule. Size L, risk low to medium because the lock code moves out of `internal/initcmd`.

## Open issues
- `internal/initcmd` already imports `internal/setupcmd`, so the classifier cannot live in `initcmd` as the issue suggests. The plan uses a new package and moves the lock parsing into it, with aliases left behind in `initcmd`.
- The issue does not say how the setup row is shown when drift is found. The plan adds an `info` row status that does not affect `Green()`, `HasDrift()` or the exit code. A maintainer may prefer other wording.
- "Enabled role" is taken to mean a role the resolved config loads; the config has no separate enabled flag.
- Issue 1265 (command center notice) will read the in-memory result through `driftWatch.Latest()`.
