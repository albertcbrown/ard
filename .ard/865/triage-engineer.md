---
role: engineer
status: done
attempt: 1
---
Adds a new keymap file in the ui package with the action registry, key-name parsing, a resolver and conflict detection, plus table tests. Handlers, config loading and goldens stay untouched. Size M, risk low.

## Open issues
- Handler arms that depend on context (enter, j/k, h/H/t/a across views 2 and 6 and the detail page) become per-screen entries sharing one action name; the plan assumes this is what the design wants. Action names become the config vocabulary for stage 2.
