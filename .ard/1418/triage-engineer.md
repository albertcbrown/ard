---
role: engineer
status: done
attempt: 1
size: L
risk: medium
blocked_by: [{issue: 1393, kind: overlap, why: "both edit keymap.go, internal/ui, keys.md and issue-and-job-pages.md; f and the focus keys need a collision check"}]
---
Makes the Description a third focus stop on the issue page with line scrolling, a position in its title and a full-page reader, then updates hints, help, docs and goldens. The plan has ten steps with key and golden tests. Size L, risk medium.

## Open issues
- The operator docked-pane issue edits the same keymap, UI and docs files. Whichever lands second must check the `f`, `enter` and focus keys for collisions.
- Another open issue about the starter update dialog also touches keymap.go, help.go and keys.go, so expect merge conflicts there.
- Bodies are stored cut at 16 KB, so the reader cannot always show the whole body; the plan adds a line saying so.
