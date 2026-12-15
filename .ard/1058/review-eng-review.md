---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change wraps the eight unchecked Close/Remove calls from the issue in `_ =` assignments (the deferred ones inside a closure), which is the standard errcheck fix. It leaves behaviour unchanged and matches the issue's finding list.

## Checks
- `go build` and `go vet` on `./internal/scanner/` showed no errors on the changed files.
- `make lint` ended with a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a file the change does not touch. I could not get a clean lint result on the changed files, so I did not confirm that the errcheck findings are gone.
- Diff coverage: skipped. The change adds no logic, only ignored return values.
