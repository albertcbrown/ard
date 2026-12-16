---
role: engineer
status: done
attempt: 1
---
Adds a Linux-only test that exercises `peekChild`, which no test ran before. No production code changes.

## Changes
- `internal/jobexec/reap_linux_test.go` (new): `TestPeekChild` checks that it returns 0 while the only child is live, returns an exited child's pid (polled with a 5 s deadline), leaves the zombie unreaped on a second peek, lets `cmd.Wait()` succeed, and then returns 0.

## Testing
- `go test ./internal/jobexec/ -count=1` passes on macOS. The new file is excluded there by its build tag.
- `GOOS=linux go vet ./internal/jobexec/` is clean, and gofmt reports nothing.
- I could not run the new test on Linux here. I did not run `make lint test`.

## Open issues
- `TestPeekChild` has not been run on Linux, so CI is its first real run.
- The optional `reapOrphans` case from the plan is not covered.
