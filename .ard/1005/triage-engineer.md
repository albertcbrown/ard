---
role: engineer
status: done
attempt: 1
---
Discards the unchecked fmt.Fprintf results explicitly at both reported places in the GitHub test fake, where the writes go to a hash that never fails. Size S, risk low.

## Open issues
- Open issue #971 also plans changes in internal/github/fake, so whichever lands second may need a rebase.
