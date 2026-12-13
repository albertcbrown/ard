---
role: engineer
status: done
attempt: 1
---
Fixes the eight errcheck findings in internal/controller by making error discards explicit. Behaviour is unchanged.

## Changes
- lock_unix.go: the flock-failure close is now `defer func() { _ = f.Close() }()`. The holder-metadata write is explicitly best effort, with a comment.
- lock_unix_test.go: explicit discards for Release, Process.Kill, Wait and os.Stdout.WriteString.
- status_test.go: the deferred `st.Close` discards its error explicitly.

## Testing
`go test ./internal/controller/` passes. `golangci-lint run ./internal/controller/...` reports no errcheck findings. No new tests, since behaviour is unchanged.

## Open issues
- Release calls in the lock tests use `_ =` rather than `t.Errorf`. The plan's `t.Errorf` option would have failed a deferred Release that follows an explicit Release.
- Lint still reports 2 staticcheck findings (for example S1024 in scheduler_test.go:398). They were there before this change and are outside this issue.
