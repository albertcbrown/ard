---
role: engineer
status: done
attempt: 1
---
Adds direct tests for `NudgeMessage` and `ResumeCommand`, so the missing-tests scanner finds a test that calls each by name. There is no production change.

## Changes
- `internal/agentjob/nudge_test.go`: `TestNudgeMessage` is table-driven and checks the exact fixed sentence for two stage/role/issue sets. `TestResumeCommand` has three subtests:
  - success: checks the captured spec fields;
  - missing credential: checks `modelauth.ErrNoCredential` and that the adapter is not called;
  - unknown agent: checks that an error is returned.

## Testing
- `go test ./internal/agentjob/ -run 'TestNudgeMessage|TestResumeCommand' -cover` passed.
- `go test ./internal/agentjob/` passed.
- `gofmt -l` and `go vet` on the package were clean.
- I did not run `make lint test` for the whole repository.
- The plan expected a non-empty `Argv`. `executor.Command` has no `Argv` field, so the test checks `Path` is non-empty.

## Open issues
None.
