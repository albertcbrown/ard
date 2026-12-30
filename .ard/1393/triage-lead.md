---
role: lead
status: done
attempt: 1
next: [triage:product-manager, triage:architect, triage:designer, triage:documentation-planner, triage:engineer]
worker: engineer
---
This is the first slice of the read-only operator pane from #1388. It adds a placeholder pane docked under every command center screen, new zoom and focus keys, and a `ui.operator` config switch. It touches every screen's view, the keymap and help, and the config schema, and it changes user-visible behaviour and the docs, so every planning role adds a section, building on the #1388 triage files.

## Routing
- triage:product-manager: a user-visible change to the command center layout and key behaviour; turn the acceptance list into requirements and keep this slice to the dock alone, with no agent and no event feed.
- triage:architect: adds a height budget to every screen's `View`, a new config key in the config types and defaults, and new keymap actions. Confirm the choices made for #1388, including `:` as the focus key, apply to this slice.
- triage:designer: the dock's size, the short-terminal collapse, focus and zoom behaviour, footer hints and help entries, and the first-run hint text.
- triage:documentation-planner: updates to the command center, keys and configuration pages, plus the command center section of the proposal.
- triage:engineer: implementation steps across `internal/ui`, the keymap and config, with goldens at the three sizes and remap and key-literal tests.
- worker engineer: Go UI, keymap and config change with golden and unit tests and doc updates.

## Open issues
- This issue shares files under `internal/ui` (keys, help, view) and `docs/site/command-center.md` and `keys.md` with #1378. Neither blocks the other, but whichever lands second must rebase. Consider linking them.
- This is part 1 of 4 of #1388. Parts #1394, #1395 and #1396 build on it, so they probably depend on this issue. The parent's design and triage sections are in `.ard/1388/`.
