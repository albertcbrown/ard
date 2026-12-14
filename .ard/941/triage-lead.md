---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds a run-now key to the command center's scanner page. It reuses the existing run-now path from the dashboard, adds a key map entry, draws the prompt and toasts on that page, and updates help, goldens and the proposal. The change is confined to the UI and key map packages plus docs, so the engineer can plan it directly.

## Routing
- triage:engineer: implementation steps across the scanner page key handling, rendering of prompt and toasts, key map entry, help text, goldens and the proposal update. This is the only triage role besides lead in this repository.
- worker engineer: Go code change in internal/ui and internal/keymap with golden and unit test updates, plus docs/proposal.md edits.

## Open issues
- Open issue #907 (log controls) plans changes to the same files: internal/ui/scannerpage.go, internal/ui/view.go, internal/ui/help.go, internal/keymap/keymap.go and docs/proposal.md. Whichever lands second will need a rebase, and the goldens may conflict.
- No product-manager, architect, designer or documentation-planner triage roles exist, so the user-visible and help-text changes get no separate triage review. The issue says the product manager has already reviewed it.
- The issue leaves the silent loss of a forced run, when no slot is free or the usage limit is hit, to a follow-up issue. This change only documents it in help.
