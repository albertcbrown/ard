---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change matches plan.md for view 2 help, footer, prompts and key fixes. The earlier stale-golden finding is fixed, and I found no new problems. Approved.

## Checks
- `go test ./internal/ui`: ok.
- `gofmt -l internal/ui`: clean. `go vet ./internal/ui`: clean.
- `make lint` was not run. The previous round found it stops on a parse error in an untouched testdata file, so I used the vet and gofmt fallback.
- Diff coverage: no profile run. The new functions have tests in help_test.go and hold_test.go.
- The diff touches no `.ard/*.md` file and adds no fetched files.

## Previous findings
- internal/ui/help_test.go (stale 120x40 help golden): resolved. `helpAboveGlossary` trims the glossary rows from the golden, and `TestHelpDrawsGlossary` checks them separately.
