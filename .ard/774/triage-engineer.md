---
role: engineer
status: done
attempt: 1
---
Adds page-specific help and a shorter footer for the issue detail page, listing only the keys its handler works, plus a table test against the key handler, regenerated goldens and a docs/proposal.md update. Size M, risk low.

## Open issues
- The proposal's Filter and Run groups have no working keys on this page, so the plan omits them; a maintainer should confirm.
- Approve (a) and the view switches are inert on this page, so they are not listed; j/k mean blocked issues here, not cards as in view 2.
- Sibling help issues edit help.go, help_test.go, view.go and docs/proposal.md, so expect merge conflicts if they run together.
