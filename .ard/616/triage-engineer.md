---
role: engineer
status: done
attempt: 1
---
Adds three conformance-suite runs in the fake's test file, each using one of the uncovered options (eventual consistency, a required check, rules unavailable) with the in-memory fake seeded to match. Size S, risk low.

## Open issues
- If the fake does not close issues linked from a merged PR, the eventual-consistency run should drop the PR factory.
