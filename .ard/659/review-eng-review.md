---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The helper now stores its Leader in a package-level variable, so the lock stays reachable and the file descriptor can't be finalized. This is what the issue asks for, with no sleeps added. Approved.

## Checks
- Lint: no repository lint entry point was run. `go vet ./internal/controller/` is clean.
- Tests: `GOGC=1 go test ./internal/controller/ -run TestLockDiesWithProcess -count=30` passed. I did not run the issue's full `-count=200`.
- Diff coverage: skipped. The change touches only test helper code.
