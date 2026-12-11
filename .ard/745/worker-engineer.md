---
role: engineer
status: done
attempt: 1
---
Adds a read-only `issues` controller loop that lists open issues (and those closed in the last 7 days) from GitHub and replaces the command center's issue cache, plus an `R` key on views 1 and 2 that wakes it through the existing run-now path. The UI still makes no GitHub call.

## Changes
- Config: `intervals.issues` (default 5m, minimum 1m) in types, defaults, raw parsing, render, key list, the golden and `docs/site/configuration.md`.
- `internal/snapshot/issues.go`: `Replace` (swaps the open set, sets as-of), `ReplaceClosed` and `Closed` (bounded at 200), shared `prepare` and `trim` helpers.
- `internal/servecmd/issues.go` (new): the `issues` loop. It uses the unwrapped reader, has `Claims() == false`, and on a list error returns it and keeps the old cache. `serve.go` registers it last and adds it to `knownLoops`. `snapshot.go` factors out `cachedIssue`.
- UI: `reload.go` (new) and `keys.go`, `model.go`. `R` toasts, wakes `loop issues` and tracks the pending refresh. A snapshot whose `issues` tick ended after the press shows `issues refreshed: N open (+a −r)` or `issue refresh failed: …`. A repeat `R` shows `already refreshing (started Ns ago)` and sends no wake. A pending refresh is dropped after 2 minutes. `r` is unchanged.
- Help and footers list `R`; UI goldens regenerated.
- `docs/proposal.md`: new `issues` loop paragraph, kill-switch exceptions, config line, `R` and `r` wording, "issues paged" wording.

## Testing
`make lint test` passes. Added: loop tests (open set replaced, closed window and cap, list error keeps cache, `Claims` and interval), a run-now test for `issues`, cache tests for `Replace` and `ReplaceClosed`, UI tests (press, repeat, done counts, failure, timeout, nil run-now, `r`), a config minimum test, and updated the rebuild and known-loops tests.

## Open issues
- The 7-day closed window and `R` on view 1 are defaults for the owner to confirm.
- The closed set is stored in the cache but not yet exposed in the snapshot (left for #744).
- Footer hints from #743 were not on this branch, so `R` was added to the existing footer strings and the help.
- The cache cap of 200 also limits the open set, as before.
