---
role: engineer
status: done
attempt: 1
---
Gives Command center view 2 (Issues) its own `?` help grouped by task, a shorter accurate footer, plain-words needs-human/hold prompts that keep the board visible, and `n`/`o`/`a` fixes, as the plan describes.

## Changes
- `internal/ui/help.go` (new): `helpFor(view)` returns view 2 sections; other views keep the old text.
- `view.go`, `stages.go`, `keys.go`, `model.go`: help rendering, footer, column and narrow hints, hold/approve prompts over the board, `n` wakes a loop, `o` opens PRs, `a` toast when no plan waits.
- Tests: `help_test.go` (new), `stages_test.go`, `hold_test.go`.
- Goldens under `internal/ui/testdata/` regenerated; new `stages-help-*` goldens.
- `docs/proposal.md`: view 2 key map and prompt wording.

## Testing
`go test ./internal/ui` passes; `gofmt -l internal/ui` is clean. Review round: regenerated the stale `stages-200x60-busy` golden with `-update` and added `TestStagesRetryKeyListedAndWorks`, which checks `t` is listed in the view 2 help and opens a prompt on a card with ard:executor:failed.

## Review findings
- `internal/ui/testdata/stages-200x60-busy.golden`: fixed: regenerated for the new footer.
- `internal/ui/help_test.go` line 220: fixed: added a test covering `t` (a separate test, since the keys-work loop uses a board without a failed card).

## Open issues
- `make lint` was not run; the earlier round found it stops on a parse error in an untouched testdata file.
