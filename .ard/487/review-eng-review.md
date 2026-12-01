---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds a table test for StatusError.Error that matches the format string in client.go:24, plus an errors.As check. It covers what the issue asks. Approved.

## Checks
- Lint: no Makefile lint run; fallback `gofmt -l` on the package reports nothing.
- Diff coverage: `go test ./internal/executor/kube/api -run StatusError -cover` passes and executes StatusError.Error, the only statement the issue named.
