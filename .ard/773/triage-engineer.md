---
role: engineer
status: done
attempt: 1
---
Refreshes the plan against main: view 5 gets its own help (`calmHelp` in `helpFor`) and a footer (`calmFooter`), with a table test against the key handler, regenerated goldens and a docs update. Size M, risk low.

## Open issues
- In view 5 `enter` expands the card, while in view 2 it opens the issue page. The help row says so. No key is rebound.
- No filter key works on this page, so the plan omits the Filter group rather than list a key that does nothing. A maintainer may prefer a "none here" row.
- Open sibling help issues edit the same files (help.go, help_test.go, view.go, goldens, docs/proposal.md). They should land one after another to avoid merge conflicts.
