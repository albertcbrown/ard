---
role: engineer
status: done
attempt: 1
---
Checks the error returns that errcheck flagged in the `internal/roles` test files, so a failed fixture setup now fails the test instead of passing silently. The branch already holds this complete implementation of the plan from an earlier run, and I made no further edits.

## Changes
- `cve_test.go`: `filepath.WalkDir` result is checked with `t.Fatal`.
- `docs_test.go`: `TestMain` discards the `os.RemoveAll` error with `_ =`, since it is cleanup and has no `t`.
- `errcodes_test.go`, `lts_test.go`, `trufflehog_history_test.go`, `trufflehog_test.go`: `os.WriteFile`, `os.Remove`, `os.Mkdir`, `os.MkdirAll` and the dropped `os.ReadFile` error are checked with `t.Fatal`.
- `roles_test.go`: a small `tok` closure checks each `dec.Token` call.

## Testing
- `golangci-lint run ./internal/roles/...`: 0 issues.
- `go test ./internal/roles/`: ok.
- No new tests; the existing suite covers the changed setup code.

## Open issues
None.
