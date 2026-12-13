---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Both earlier stages are now on main: the action registry (#865) and the keyboard config block with the local config file (#866). This stage is no longer blocked. It is a refactor inside internal/ui that moves the global, dashboard, calm and header key handlers onto named actions and adds UI tests. Default behaviour stays the same and the design was settled in #795, so only the engineer needs to plan it.

## Routing
- triage:engineer: lists the handler arms to convert in keys.go, dashfocus.go, calm.go and header.go, says how the UI gets the loaded map, and writes the test plan (remapped key test, goldens unchanged).
- worker engineer: code change in internal/ui with unit and golden tests.

## Open issues
- The registry no longer lives at internal/ui/keymap.go. Stage 2 moved it into its own leaf package, internal/keymap. The plan should use the new location.
- The engineer should check whether the merged config is already passed into the UI model, or whether this stage has to wire it through.
- #868, #869 and #870 are sibling stage-3 issues in the same package. Landing them one at a time will keep merge conflicts in keys.go small.
