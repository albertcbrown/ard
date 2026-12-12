---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The previous blocking finding is fixed: the help goldens now cut the frame at the "Blocking reasons" row, so a glossary change no longer breaks them. `go test ./internal/ui` passes, and the change follows plan.md.

## Checks
- `go test ./internal/ui`: ok.
- `gofmt -l internal/ui` and `go vet ./internal/ui`: clean.
- `make lint` was not run. The previous round found it stops on a parse error in an untouched testdata file, so I used the vet and gofmt fallback.
- Diff coverage: no profile run. Every new function (`helpFor`, `helpLines`, `cardPR`, `stageWake`, `stagesFooter`, `PRURL`, `openURL`, the `a` no-plan toast, the hold prompt wording) has a test in help_test.go or hold_test.go.
- The diff touches no `.ard/*.md` file and adds no fetched files.

## Previous findings
- internal/ui/help_test.go (stale 120x40 help golden): resolved. `helpAboveGlossary` trims the glossary rows, and `TestHelpDrawsGlossary` checks them separately.
