---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This adds keyboard focus to the dashboard boxes and lets enter drill into what is selected, as the first slice of the command-center split. It is a terminal UI change confined to internal/ui, plus the help screen, the footer and one docs bullet. The engineer plans it and the engineer worker builds it. The drill-in it reuses is already in the code, so nothing blocks it.

## Routing
- triage:engineer: plan the focus field, the box order for each layout width, the per-box selection, the enter targets, the esc navigation stack, removing the expand field, and the key tests and golden frames at 120x40 and 80x24.
- worker engineer: the code, test and docs change in internal/ui and docs/proposal.md, checked with make lint test.

## Open issues
- This repository has no product-manager, designer, architect or documentation-planner triage roles, so the engineer's plan must also cover the user-visible key bindings, the footer and help text, and the docs/proposal.md update.
- The change also affects behaviour from parts 2 and 3 of the split and from the separate issue that adds the n key. The plan should keep enter on the Running and Jobs boxes as an interim action that those later issues will replace.
