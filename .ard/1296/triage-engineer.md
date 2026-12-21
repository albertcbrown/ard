---
role: engineer
status: done
attempt: 1
---
Bumps modernc.org/sqlite from v1.62.0 to v1.64.0 with `go get` and `go mod tidy`, checks the release notes against the state database setup, then runs lint, tests and a CGO-off build. The existing plan was re-checked against current main and still applies. Size S, risk low.

## Open issues
- #1295 also edits go.mod and go.sum, so whichever lands second may need a rebase and a re-run of `go mod tidy`.
