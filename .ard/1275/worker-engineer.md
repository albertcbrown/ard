---
role: engineer
status: done
attempt: 1
---
Checks the error returned by `workspace.RemoveAllWritable` in the sweep test cleanup, which clears the errcheck lint finding.

## Changes
- internal/reaper/sweep_test.go: the cleanup closure reports a removal failure with `t.Errorf`. Paths the sweep already removed return nil, so they don't fail.

## Testing
Ran `go test ./internal/reaper/...`, which passed, and `gofmt -l`, which reported nothing. I did not run `make lint`.

## Open issues
None.
