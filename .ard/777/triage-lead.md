---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds page-specific help and a matching footer for the command center's config screen. It reuses the per-view help builder that already exists in internal/ui/help.go. The change stays inside internal/ui plus one docs update, so the engineer can plan it alone and the engineer worker can implement it.

## Routing
- triage:engineer: list the keys the config screen handles today, then plan the help sections, the footer, the table test against the key handler and the golden regeneration.
- worker engineer: UI code, tests, goldens and the docs/proposal.md key description.

## Open issues
- Sibling issues for other pages (#770 to #776) will also edit internal/ui/help.go, help_test.go, keys.go, view.go and docs/proposal.md. Expect merge conflicts. Landing them one at a time will make conflicts easier to handle.
- This is a user-visible change to the TUI, but this repository has no product-manager, designer or documentation-planner triage role. The engineer's plan has to cover wording and the 80-cell footer limit.
