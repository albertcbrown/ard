---
role: engineer
status: done
attempt: 1
---
Fixes the errcheck lint findings in internal/jobpre so unchecked error returns are either handled or explicitly discarded where best-effort.

## Changes
- internal/jobpre/pre.go: deferred closes of read-only files and the temp-file cleanup use `_ =`; the error-path `tmp.Close()` calls are discarded so the original error is returned; `os.Setenv` failures are now returned as a wrapped error.
- internal/jobpre/pre_test.go: `os.MkdirAll`, `os.Symlink` and `os.Remove` results are checked with `t.Fatal`.

## Testing
Ran `go test ./internal/jobpre/` (pass), `gofmt -l` (clean) and `golangci-lint run ./internal/jobpre/...` (0 issues). No new tests; the new Setenv error branch is not practically reachable.

## Open issues
None.
