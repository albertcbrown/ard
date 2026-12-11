---
role: engineer
status: done
attempt: 1
---
Replaces the Next tick bar rows on the dashboard with one aligned line per loop (name, live countdown, `every`), shared with the scanner rows, and documents it. This round resolves the merge of main into the branch.

## Changes
- internal/ui/dashboard.go and tests: new countdown formatter and shared loop/scanner column layout; bar rendering removed.
- internal/ui/testdata/*.golden: regenerated.
- docs/proposal.md: view 1 text describes the per-loop table.
- internal/servecmd: changes merged from main.

## Testing
Ran `go test ./internal/ui/ ./internal/servecmd/`; both pass. Goldens were regenerated with `-update` after the merge.

## Conflicts
- docs/proposal.md: kept main's new view 1 text (ard: label filter, idle rows) and put the branch's Next tick description in place of "a countdown bar per loop".
- internal/ui/testdata/*.golden (21 files): took the branch side, then regenerated with `go test ./internal/ui/ -update`.

## Open issues
- main contains a stray `docs/proposal.md-e` (a sed backup holding conflict markers). I removed it from the merge so no markers remain. Restore it if that deletion is unwanted.
