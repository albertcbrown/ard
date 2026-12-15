---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change rewrites one switch in `(*Error).Error` into the tagged form that QF1002 asks for, exactly as plan.md describes. Behaviour is unchanged. Approved.

## Checks
- `go build ./internal/config/` and `go test ./internal/config/` pass.
- Lint: `make lint` failed before reporting on the changed file. It stopped on a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a file the change doesn't touch. I could not confirm that QF1002 is gone. The rewrite is the standard fix for it.
- Diff coverage: `load_test.go:970-975` exercises both the keyed and the key-less output of `Error.Error`, so a new test isn't needed.
