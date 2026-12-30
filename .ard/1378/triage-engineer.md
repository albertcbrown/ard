---
role: engineer
status: done
attempt: 1
size: L
risk: medium
blocked_by: [{issue: 1377, kind: overlap, why: "both edit starter.go, keymap.go and the keys and command-center docs"}]
---
Makes the starter update dialog show an explicit apply line at top and bottom and cancel only on esc, n or q. It also binds the update key on the config screen with help, hints and a drift summary, and adds a help-completeness test, golden tests and doc updates. Size L, risk medium.

## Open issues
- Edited-file names may not be in the snapshot's starter view; the worker should show counts only rather than add snapshot fields.
- The help-completeness test may expose help gaps on other screens; the plan fixes or allowlists them in the same change.
- Overlaps with the other open starter update dialog issue; land them one after the other.
