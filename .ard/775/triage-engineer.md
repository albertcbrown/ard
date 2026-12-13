---
role: engineer
status: done
attempt: 1
---
Refreshes the plan against main: adds a page-specific help list and a shorter footer for the job detail page, with a table test that checks the help against the key handler, regenerated goldens and a proposal doc update. Size M, risk low.

## Open issues
- The job page handles no keys for Change the issue, Filter or Run, so those groups are omitted to avoid listing keys that do nothing; a maintainer may want to confirm.
- `enter` and `j/k` mean something different here than in view 2 (they pick and view a file); the help rows say so.
- The job help skips the "Blocking reasons" glossary, as the config page does.
- Sibling help issues touch help.go, view.go, help_test.go, goldens and docs/proposal.md and will likely conflict.
