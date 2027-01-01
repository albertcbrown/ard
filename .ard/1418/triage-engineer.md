---
role: engineer
status: done
attempt: 1
size: L
risk: medium
---
Rechecked the existing implementation plan against main: the keymap and issue-page code it names still match, so it stands with only small line-number drift. It makes the Description a third focus stop with scrolling, a position in its title and a full-page reader, then updates hints, help, docs and goldens. Size L, risk medium.

## Open issues
- The earlier worker branch for this issue has not reached main (internal/ui/descpage.go does not exist there), so the plan is unchanged and still to be implemented.
- A previous attempt reported TestRealDocsCommandsExist failing on docs/site/cli.md independent of this change; check it is green on main before relying on make test.
- Step 7 starts the reader at the panel's scroll number, while the design says to start at the first source line shown. Follow the design; the two differ when widths differ.
- Other open issues (operator pane work, #1396 and #1388) edit keymap.go, internal/ui and the keys and issue-page docs, so expect merge conflicts and check the f, enter and focus keys for collisions.
- Bodies are stored cut at 16 KB, so the reader cannot always show the whole body; the plan adds a line saying so.
