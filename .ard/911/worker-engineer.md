---
role: engineer
status: done
attempt: 1
---
Adds an `m` key that inserts a marker line at the end of a live log, so a reader can find what came after it. Marks are stored by entry sequence outside the held entries, so trimming and tail merges are untouched.

## Changes
- Key map: new `mark` action on the log screen, key `m`.
- `internal/ui/logview.go`: `logMarks` (deduplicated, capped at 50, pruned on trim), `insertMarks` and `markKey` (toast on finished or empty logs).
- Log tab and job page: marks applied inside the lines cache, part of the cache key, dropped on job switch. Scanner page: toast only.
- Help text, `docs/proposal.md` and goldens updated.
- Fix round: `docs/site/keys.md` gained the missing `log mark` row that the docs check requires.

## Testing
The previous run failed in `internal/docscheck` (`TestRealKeysPageMatchesRegistry`: keys.md missing row `log mark`). I added the row. `go test ./internal/docscheck` now passes. All other packages passed in the earlier full run.

## Open issues
- The scanner page gets only the toast, as the plan says; a maintainer should confirm.
