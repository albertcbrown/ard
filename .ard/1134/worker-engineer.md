---
role: engineer
status: done
attempt: 1
---
Drops the redundant embedded `env` selector in two committer tests (`c.env.live()` becomes `c.live()`), clearing both staticcheck QF1008 findings. Behaviour is unchanged.

## Changes
- internal/committer/protected_test.go: line 87 uses the promoted `c.live()`.
- internal/committer/transient_test.go: line 146 uses the promoted `c.live()`.

## Testing
- `go test ./internal/committer/` passes.
- `golangci-lint run ./...` in the package no longer reports QF1008.

## Open issues
- The linter still reports an unrelated ST1018 in code_test.go:56 (zero-width character in a string literal). It is outside this issue and was left alone.
