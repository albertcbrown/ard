---
role: engineer
status: done
attempt: 1
---
Bumps golang.org/x/sys from v0.50.0 to v0.51.0 with `go get` and `go mod tidy`, then runs build, lint and tests. Only go.mod and go.sum change. Size S, risk low.

## Open issues
- Other dependency-bump issues (#1208, #1209, #1210) also edit go.mod and go.sum, so rebase conflicts are likely. Resolve them by re-running `go mod tidy`.
