---
role: engineer
status: done
attempt: 1
---
Bumps pflag from v1.0.9 to v1.1.0 in go.mod and go.sum, checks the one importer in internal/cli for API changes, and verifies help output is unchanged. Size S, risk low.

## Open issues
- The sibling dependency bumps also edit go.mod and go.sum, so a rebase may be needed.
- If the release changes flag parsing or help output in a user-visible way, a maintainer should decide whether to take it.
