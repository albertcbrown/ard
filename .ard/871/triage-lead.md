---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This stage makes the TUI help screens, footers and key-naming toasts and prompts show keys from the effective key map instead of fixed key names. The earlier stages it waited for have now landed: internal/keymap exists, internal/config/keyboard.go loads the keyboard block and config.local.yaml, and the stage-3 handler moves are merged. So it is no longer blocked and goes to the engineer for a plan.

## Routing
- triage:engineer: list every help, footer, toast and prompt string that names a key, map each one to its action, and plan the remapped-config goldens (repo file and local file) while keeping the existing goldens and footer width tests unchanged.
- worker engineer: changes to internal/ui plus golden tests. This is the only worker role.

## Open issues
- Since the last triage the issue body was edited. The edit adds the owner decision on config.local.yaml, which matches the code already on main, so routing stays the same.
- Open issues 901, 902 and 903 also plan edits to internal/ui/help.go, keys.go, detail.go and jobpage.go. Expect merge conflicts or golden churn, whichever lands second. Sequence them if that matters.
- The repo only has triage:engineer, so no separate product or design review covers the user-visible help text. The design in 795 already defines that text.
