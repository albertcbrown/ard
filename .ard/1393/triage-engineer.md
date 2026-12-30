---
role: engineer
status: done
attempt: 1
size: L
risk: medium
blocked_by: [{issue: 1378, kind: overlap, why: "both edit internal/ui keys, help and view files and the keymap"}]
---
Adds the docked placeholder operator pane, the zoom and focus keys and the `ui.operator` switch, following the architect's design with nine steps across keymap, config, UI, servecmd and docs. Size L, risk medium because it changes every screen's rendering and key dispatch.

## Open issues
- Overlaps #1378 on `internal/ui` and keymap files; whichever lands second rebases.
- Existing key maps binding `z` or `:` will fail validation after this change.
