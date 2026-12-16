---
role: engineer
status: done
attempt: 1
---
Adds tests that call ExecGit and HostReach by name and run Local.dockerKill against a fake docker script, closing the three coverage gaps the scanner reported. No production code changes.

## Changes
- internal/executor/local/coverage_gaps_test.go (new, unix only): TestExecGit (bin "" and "git" resolve HEAD in a temp repo, unknown rev errors, custom bin kept), TestHostReach (non-empty, expected entries, fresh slice), TestDockerKill (fake docker records `kill --signal TERM ard-x`; failing docker tolerated).

## Testing
Ran `go vet` and gofmt on the package, then `go test ./internal/executor/local/` and the three new tests with -cover; all pass. I did not run `make lint test` for the whole repository.

## Open issues
None.
