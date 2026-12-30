---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A terminal UI change: the starter update dialog gets a clear apply line at the top and bottom and stops closing on a stray key, the starter update key is also bound on the config screen, and a new test checks that every screen binding shows up in that screen's help. Engineer is the only triage role in this repository, so it plans the whole change, including golden tests and the doc updates.

## Routing
- triage:engineer: implementation steps for the dialog in internal/ui, the config screen binding in internal/keymap, the help-completeness test, golden tests at wide and narrow widths, and the updates to the command-center and keys docs.
- worker engineer: code, test and docs change. It needs no network.

## Open issues
- Open issue 1377 plans changes to the same files: internal/ui/starter.go, internal/keymap/keymap.go and the command-center and keys docs. Whichever lands second will need a rebase, so the two should probably not run at the same time.
- The help-completeness test may find bindings on other screens that are missing from help today. Those gaps need fixing in the same change, or the test will fail.
- No product-manager, designer or documentation-planner roles exist, so the user-facing wording and the doc changes rest on the engineer plan and the eng-review reviewer.
