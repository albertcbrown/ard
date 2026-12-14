---
role: engineer
status: done
attempt: 1
---
Explicitly discards the return values of two `fmt.Fprintf` calls that write to a sha256 hash in the GitHub fake, which clears the errcheck findings. Hash writes never fail, so behaviour is unchanged.

## Changes
- internal/github/fake/fake.go: `_, _ = fmt.Fprintf(h, ...)` in ListPRsETag and ListIssuesDelta, with a short comment on the first.

## Testing
Ran `go test ./internal/github/fake`, which passes, and `gofmt -l`, which is clean. I did not run `make lint`, so the lint result is unconfirmed.

## Open issues
None.
