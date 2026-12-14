# Plan for #1005

## Implementation

### Steps
1. `internal/github/fake/fake.go` line 850 (in `(*Fake).ListPRsETag`): change `fmt.Fprintf(h, ...)` to `_, _ = fmt.Fprintf(h, ...)`. `h` is a `sha256` hash, whose `Write` never returns an error, so discarding explicitly satisfies errcheck without behaviour change. Add a short comment on the first use saying hash writes never fail.
2. Same file, line 885 (in `(*Fake).ListIssuesDelta`): same change, `_, _ = fmt.Fprintf(h, ...)`.
3. Run `make lint test`, then confirm no other `fmt.Fprintf` in the package is flagged (`grep -n Fprint internal/github/fake/fake.go` shows only these two).

### Network inputs
None.

### Test plan
- No new tests: behaviour is unchanged. Existing ETag tests in `internal/github/fake` (ListPRsETag and ListIssuesDelta NotModified cases) must still pass.
- Command: `make lint test`. Lint must report no errcheck findings for `internal/github/fake`.

### Risk
Low. Test fake only; no public interface or protected path change. Open issue #971 also plans edits in `internal/github/fake`, so whichever lands second may need a rebase.

### Size
S. File touched: `internal/github/fake/fake.go` (2 changed lines, plus an optional comment).
