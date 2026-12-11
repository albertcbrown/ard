---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change follows plan.md: view 2 gets its own help, footer, prompt wording, `n`/`o`/`a` handling and goldens. Nothing blocking was found, and the previous round's findings are still fixed.

## Checks
- `go vet ./internal/ui` and `gofmt -l internal/ui` are clean. `make lint` was not run; the previous round found it stops on a parse error in an untouched testdata file, so the vet and gofmt fallback was used.
- `go test ./internal/ui` passes, goldens included.
- Diff coverage: no profile run. Every new function (`helpFor`, `cardPR`, `stageWake`, `stagesFooter`, `PRURL`, `openURL`, the `a` no-plan toast) has a dedicated test in help_test.go.
- The diff touches no `.ard/*.md` file and adds no fetched files.

## Previous findings
- internal/ui/testdata/stages-200x60-busy.golden: resolved.
- internal/ui/help_test.go (missing `t` in the keys-work check): resolved; `TestStagesRetryKeyListedAndWorks` covers it.
