---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The dashboard's Recent events box advertises a log key that no action is bound to. The fix adds a remappable dashboard action that opens the controller log in the existing shared log viewport and builds the hint from the effective key. It stays within the UI and keymap packages plus two docs pages, so only the engineer needs to plan it.

## Routing
- triage:engineer: implementation steps for the new keymap action, the viewport wiring for the controller log, the hint rendered from the effective key (dropped when no log path is available), test coverage for the box title, and the keys.md and command-center.md updates.
- worker engineer: code, test and docs change in internal/keymap, internal/ui and docs/site.

## Open issues
- This is a small change in user-visible behaviour and key bindings. No product-manager, designer or documentation-planner triage role exists, so the engineer's plan must cover the key choice, the hint wording and the docs.
- Open issues 1226 and 1220 also touch internal/ui (dashboard.go, help.go, logview.go), and 1261 edits command-center.md. Expect merge conflicts.
