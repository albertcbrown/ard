---
role: engineer
status: done
attempt: 1
---
Bumps modernc.org/sqlite to v1.64.0 with `go get` and `go mod tidy`, then checks the release notes and runs lint, tests and a CGO-off build. Size S, risk low.

## Open issues
- #1295 also edits go.mod and go.sum, so whichever lands second may need a rebase and a re-run of `go mod tidy`.
