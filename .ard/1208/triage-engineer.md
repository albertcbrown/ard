---
role: engineer
status: done
attempt: 1
---
Bumps the doublestar glob dependency from v4.10.4 to v4.10.7 in go.mod and go.sum, then runs build, lint and tests. The plan was re-checked against main after the blocking issues closed and still applies. Size S, risk low.

## Open issues
- Sibling dependency issues 1209 and 1210 also edit go.mod and go.sum, so later pull requests may need a rebase.
