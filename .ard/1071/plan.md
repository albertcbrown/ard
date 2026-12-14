# Plan for #1071

## Implementation

### Steps
1. `internal/worker/run.go`, in `(*job).round` (the fetch-retry branch near line 667): change `rf, perr, ok = jb.peekRole(s.h)` to `rf, _, ok = jb.peekRole(s.h)`. `perr` is never read after the retry, so the assignment is ineffectual; discarding it matches the later retry in the `ErrFetchedMissing` case (`rf, _, ok = jb.peekRole(s.h)`). `perr` is still used earlier in the function, so it stays declared. Behaviour does not change.
2. Run `make lint test` and confirm ineffassign no longer reports `perr` in `internal/worker`. Do not touch other lint findings in this file (issue 1069 covers errcheck in the same package).

### Network inputs
None.

### Test plan
- No new tests: this is a no-behaviour-change edit.
- Existing worker tests cover the fetch-retry path (`go test ./internal/worker/...`); the full command is `make lint test`.
- Check: `make lint` reports no ineffassign finding for `internal/worker/run.go`.

### Risk
Low. One identifier replaced inside one function. No protected paths, public interfaces, migrations, security-sensitive code or concurrency. A merge conflict with #1069 is possible if both edit `run.go`.

### Size
S. Files touched: `internal/worker/run.go` (1 line).
