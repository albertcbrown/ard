---
role: engineer
status: done
attempt: 1
---
Plans explicit discards (`_ =`, `_, _ =`) for all unchecked errcheck returns in internal/github, using deferred closures for `defer resp.Body.Close()`. No behaviour changes. Size S to M, risk low.

## Open issues
- Issue 904 also edits internal/github/http_test.go, so whichever lands second may need a rebase.
- The repository's `make lint` is only go vet and gofmt, so errcheck is verified with golangci-lint if available locally, otherwise by reading the diff.
