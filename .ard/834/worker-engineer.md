---
role: engineer
status: done
attempt: 1
---
Clears the seven errcheck findings in internal/effects without changing behaviour: production code discards errors explicitly, and tests now fail on setup, write and close errors.

## Changes
- dryrun.go: `_, _ = fmt.Fprintf(h, ...)` with a comment that hash writes never fail.
- ledger.go: close errors on the trim/repair error paths and the read-only `Issues` defer are discarded explicitly; returned errors are unchanged.
- approve_test.go, effects_test.go: `d.Close`, `f.Close`, `f.WriteString`, `os.OpenFile` and `os.WriteFile` errors are checked with `t.Fatal`; the concurrent-test defer discards explicitly.

## Testing
`go vet ./internal/effects`, `go test ./internal/effects` and `golangci-lint run ./internal/effects/...` all pass (0 issues). I did not run the full `make lint test`.

## Open issues
None.
