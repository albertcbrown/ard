---
role: engineer
status: done
attempt: 1
---
Adds a read-only starter drift check that compares the repository's `.ard/` role files with the built-in starters and the lock, and reports it from `ard serve`, `ard setup` and `ard config check`. This tells an operator when a role file such as the cve `scan` lags the starter.

## Changes
- `internal/starterdrift/` (new): lock parsing moved here from `initcmd`; `Classify` returns per-file states (current, starter_updated, edited_and_starter_changed, missing, dropped); version guard (`binary_older`); warning/notice severity; `Summary()`; `CheckFS`, `CheckSnapshot` and `CheckRef` loaders. It reads only the given `fs.FS`.
- `internal/initcmd/lock.go`: now aliases to `starterdrift` (`Lock`, `ParseLock`, `LockPath`); `sameFiles` became a plain function (call sites and one test updated). `ard init` behaviour is unchanged.
- `internal/servecmd/starterdrift.go`, `cfgloader.go`, `serve.go`: `driftWatch` logs one `starter.drift` event at the first load and on each SHA change (file list at debug), keeps `Latest()` for the command center.
- `internal/setupcmd/`: new `info` row status and a `starter` row; it never affects `Green()`, `HasDrift()` or the exit code. `internal/cli` passes the build version to setup and config check.
- `internal/configcmd/config.go`: prints `ard config check: starter: <summary>` on stderr.
- `docs/proposal.md` (ard init paragraph, Observability) and `docs/layout.md`.

## Testing
`make lint test` passes. New tests: table-driven `starterdrift` tests for each state, the mode-only difference, the version guard, severity, summary and a missing lock; servecmd tests for the SHA-change logging, debug file list and `cfgLoader.Load`; a setup test for the ok and drift rows (exit-code neutral); a config check test for `starter: ok` and a drifted scan. Existing config check tests now ignore the new stderr line.

## Open issues
- `go vet` prints a parse error for `internal/roles/testdata/docs/skips/src/_x.go`; it exists on main and does not fail the run.
- "Enabled role" means a role the resolved config loads, as the plan states. A role with no loaded config counts as disabled (notice).
