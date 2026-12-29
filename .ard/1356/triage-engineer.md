---
role: engineer
status: done
attempt: 1
inputs:
  - path: go.mod
    provider: worker
    url: https://proxy.golang.org/github.com/charmbracelet/x/ansi/@v/v0.12.3.zip
---
Bumps github.com/charmbracelet/x/ansi from v0.12.2 to v0.12.3 in go.mod and go.sum with `go get` and `go mod tidy`, then runs the build and tests. Size S, risk low.

## Open issues
- The worker needs network access to reach the Go proxy and checksum database.
- Other open dependency bumps also edit go.mod and go.sum, so the later PR to merge may need a rebase.
