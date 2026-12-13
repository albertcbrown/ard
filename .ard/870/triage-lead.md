---
role: lead
status: blocked
attempt: 1
---
This stage moves the key handlers for the job page, scanner page, run-now prompt and dashboard limits in internal/ui onto named actions. Stage 1 (#865, the action registry in internal/ui/keymap.go) is now on main. Stage 2 (#866, the `keyboard:` config block and `.ard/config.local.yaml`) is still in triage, and the config loader cannot load a keyboard map yet, so this work cannot start.

## Routing
None for now. Once #866 merges, route it to triage:engineer with worker engineer. The stage is a refactor inside internal/ui with UI tests, and #795 already settles the design.

## Open issues
- Waits for #866 (keyboard config block and the local config file) to merge.
- #900 also plans changes to internal/ui/jobpage.go and its tests. Landing #900 and this stage one after the other will avoid merge conflicts.
- Siblings #867, #868 and #869 change nearby key-handling code in internal/ui. Landing the stages in order will reduce conflicts in shared helpers.
