---
role: engineer
status: done
attempt: 1
---
Fixes the unchecked error returns in internal/servecmd by discarding them explicitly in best-effort cleanup and print paths, and by checking them in test setup. Behaviour is unchanged. Size S to M, risk low.

## Open issues
- The sibling lint issue for the same package touches other files in it. Merging the two pull requests one after the other avoids conflicts.
- The plan asks the worker to check the type of `closeFn` in rebuild.go before editing it.
