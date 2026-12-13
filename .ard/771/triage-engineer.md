---
role: engineer
status: done
attempt: 1
---
Adds page-specific help for the master-detail view (Move, Look, Change the issue, Other) using the existing per-view help function, a shorter footer ending in `? all keys`, a table test tying the help to the key handler, regenerated goldens and the key description in docs/proposal.md. Size M, risk low.

## Open issues
- The view has no filter or run keys today, so those groups are left out until the filter issue lands.
- Sibling help issues touch the same help, footer and docs paragraph; expect merge conflicts and rebase before the PR.
