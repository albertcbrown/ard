---
role: engineer
status: done
attempt: 1
---
Bumps github.com/bmatcuk/doublestar/v4 from v4.10.7 to v4.10.9 in go.mod and go.sum with `go get` and `go mod tidy`, then runs the lint and test suite. Size S, risk low. The glob matcher backs the protected-path checks, so the config tests matter.

## Open issues
- Open issue 1295 also edits go.mod and go.sum, so one of the two branches may need a rebase.
- The module fetch needs network. The engineer worker role has it.
