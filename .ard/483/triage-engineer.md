---
role: engineer
status: done
attempt: 1
---
Adds test-only coverage in internal/closeout that calls NewCommitter, NetworkRound and ReviewChanged by name. It covers the nil-committer error branches, every bounce decision, and the unrun paths of ReviewChanged. Size S to M, risk low.

## Open issues
None.
