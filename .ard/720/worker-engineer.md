---
role: engineer
status: done
attempt: 1
---
Adds a confirmed `H` key to the command center that toggles `ard:hold` on the selected issue only, by generalising #712's injected label function to take the label. View 2 now moves between stages with the arrow keys only, and `h` toggles needs-human there as in every other view.

## Changes
- `internal/ui` (model, keys, stages, view): the hold function takes a label; `h` is needs-human and `H` is hold in the list views, view 2 and the drill-in; the prompts, footers and help are updated; `holdKeyFor` is removed. A hold toast says the running worker job finishes first when the issue has a running worker job (not in dry-run).
- `internal/servecmd/hold.go`, `ui.go`: `ard:hold` is added or removed on the issue only, with no PR listing. Release wakes triage. Dry-run only logs. Any other label is an error. The needs-human path is unchanged.
- Tests: `internal/ui/hold_test.go`, `stages_test.go` and `internal/servecmd/hold_test.go`, `uiserve_test.go`. Goldens: two new prompt frames, and the regenerated help and view-2 frames.
- `docs/proposal.md`: command-center keys.

## Testing
- `go test ./internal/ui ./internal/servecmd` passes, with goldens regenerated and reviewed.
- Added tests: the H prompts in views 1, 3 and 4, view 2 and the drill-in; the label passed to the function; independence from needs-human; view-2 `h`/`l`/arrows; the running-job toast; servecmd hold, release, dry-run and unknown label against the GitHub fake.
- `make lint` stops at `go vet` on `internal/roles/testdata/docs/skips/src/_x.go` (a syntax error in a test fixture that my change does not touch), so it was not run to the end. I did not run the full `make test`.

## Open issues
- The issue detail page (#718) has not landed, so it is not covered.
- `make lint` fails on the testdata fixture above.
- The view 4 prompt is only shown in the footer, because the view has no issue rows. The key still opens the prompt.
