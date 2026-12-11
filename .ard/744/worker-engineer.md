---
role: engineer
status: done
attempt: 1
---
Adds filters and search to command center view 2 (the Pods stage board): `f`/`F` cycle `ard`, `workable`, `open`, `all`, and `/` opens a live search by number prefix or title. The header shows the active filter and search, so an owner can narrow the board to what ard can pick up.

## Changes
- `internal/labels/ard.go`: new `HasArd` (the single `ard:` label rule) and `Workable` (label-only rule mirroring the worker and triage exclusions and the `require_approval` check).
- `internal/snapshot`: new `Snapshot.RequireApproval`, set in `deriveOpen`.
- `internal/ui/stagesfilter.go`: filter type and cycling, pure `filterCards`, `matchCard`, unlabelled open issues in Intake as `no ard label` (open/all), `stageCols`, search key handling.
- `internal/ui/stages.go`, `keys.go`, `model.go`, `view.go`: cards carry labels; `f`/`F`/`/`/`esc` in view 2; search mode swallows every key (checked before the global keys, ctrl+c still quits); selection moves to a valid card after a filter or query change; search line at the top of the body; header `[2 Pods · workable · /flaky 3]`, with the search part dropped first when the row is too narrow; view-2 footer and help text.
- `docs/proposal.md`: view-2 filters, search and header display.
- Goldens: new `stages-120x40-busy-workable` and `stages-80x24-busy-search`; existing view-2 and help goldens regenerated (header now shows `· ard`, footer and help list the new keys).

## Testing
`make lint test` passes. Added `TestHasArd`, `TestWorkable` (label by label), `TestFilterCards`, `TestFilterCycle`, `TestMatchCard` (including a hostile title), `TestSearchKeys` (typing `h`, `a`, `q`, `2` acts on nothing; enter keeps, esc clears), `TestFilterKeysAndSelection`, `TestStagesHeader` and the two goldens. The busy test fixture's issue 538 now carries an `ard:` label.

## Open issues
- `open` and `all` only cover open issues ard has seen; there is no closed-issue data until #745 lands, so `all` adds no closed cards. The help says so.
- The plan expected existing goldens to stay unchanged; they changed because the issue asks for the filter in the header and the footer lists the new keys.
- The view is still named Pods (#740 renames it) and the footer is #743's; a rebase is likely. #739's helper is not on main, so `labels.HasArd` is new here; the Dashboard should switch to it.
- `make lint` prints a gofmt parse note for an intentionally broken testdata file; it was there before this change.
