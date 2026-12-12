---
role: engineer
status: done
attempt: 1
---
Adds page-specific help and a shorter footer for the job detail page, built on the existing per-view help helpers, with a table test that checks the help list against the key handler. It also regenerates the goldens and updates the proposal's key description. Size M, risk low.

## Open issues
- The job page handles no keys for Change the issue, Filter or Run, so the plan omits those groups to avoid listing keys that do nothing; a maintainer may want to confirm.
- `enter` and `j/k` mean something different here than in view 2 (they pick and view a file); the help rows say so.
- Sibling help issues touch the same files and will likely conflict.
