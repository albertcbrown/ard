---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds one test, TestTick, that calls Closer.Tick directly. It covers a successful close and the no-bot-identity error path, which is what the issue asks for. Approved.

## Checks
- Lint: `make lint` (go vet ./... and gofmt -l .) fails on `internal/roles/testdata/docs/skips/src/_x.go`, a testdata file the change doesn't touch. `go vet` and `gofmt -l` on `./internal/scanner/stale` are clean.
- Diff coverage: `go test -run TestTick -coverprofile ./internal/scanner/stale` passes, and Closer.Tick is at 100.0%. Every added line is executed.
