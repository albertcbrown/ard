---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change applies De Morgan's law to one condition in a test, and the new condition is logically equivalent to the old one. Approved.

## Checks
- Lint: `golangci-lint run ./internal/servecmd/...` reports nothing for `reaping_test.go`. The 24 issues it does report (errcheck and staticcheck) are in other files, and the change didn't touch them.
- Tests: `go test ./internal/servecmd/ -run TestStartupHookOrder` passes.
- Diff coverage: skipped. The only changed line is inside an existing test.
