---
role: engineer
status: done
attempt: 2
size: L
risk: medium
---
Refreshes the plan against main, which now has the replace toggle in the starter update dialog. The plan adds an explicit apply line at top and bottom, cancels only on esc, n or q, binds the update key on the config screen with help, hints and a drift summary, and adds a help-completeness test, golden tests and doc updates. Size L, risk medium.

## Open issues
- Edited-file names may not be in the snapshot's starter view; the worker shows counts only rather than adding snapshot fields.
- The help-completeness test may expose help gaps on other screens; the plan fixes or allowlists them in the same change.
