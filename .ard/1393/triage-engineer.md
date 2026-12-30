---
role: engineer
status: done
attempt: 1
size: L
risk: medium
blocked_by: [{issue: 1418, kind: overlap, why: "both edit internal/ui model, help and keymap files and docs/site/keys.md"}]
---
Refreshed the plan against main: the symbols it names still exist, so the nine steps stand. They add the opt-in docked placeholder operator pane, the zoom and focus keys and the `ui.operator` switch, across keymap, config, UI, servecmd and docs. Size L, risk medium because every screen's rendering and key dispatch changes.

## Open issues
- Another open issue edits the same UI, keymap and docs files; whichever lands second rebases.
- Existing key maps that bind `z` or `:` to another action will fail validation after this change.
