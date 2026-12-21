---
role: engineer
status: done
attempt: 1
---
Checks the error from `db.Close` in the two test cleanups in the scanner synthetic-open test, so errcheck no longer reports them. A close failure now fails the test.

## Changes
- internal/scanner/synthetic_open_test.go: both `t.Cleanup` closures call `db.Close()` and report a failure with `t.Errorf`.

## Testing
- `gofmt -l internal/scanner` printed nothing.
- `go test ./internal/scanner/` passed.
- `make lint` stopped on a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a file I did not touch. I did not get a clean lint result, so I haven't confirmed the errcheck finding is gone.

## Open issues
- `make lint` fails on the unrelated testdata parse error above, so the errcheck result for this file is unconfirmed.
