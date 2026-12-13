---
role: lead
status: blocked
attempt: 1
---
This stage moves the global, dashboard, calm and header key handlers in internal/ui onto named actions. Stage 1 (#865, the action registry in internal/ui/keymap.go) is now on main. Stage 2 (#866, the `keyboard:` config block and `.ard/config.local.yaml`) is still open, and the config loader has no keyboard support yet, so this work still cannot start.

## Routing
None. Once #866 merges, the expected routing is triage:engineer with worker engineer. That stage is a refactor inside internal/ui with UI tests, and its design is already settled in #795.

## Open issues
- Waits for #866 (keyboard config block and the local config file) to merge.
- The issue body changed after the first triage. The only substantive change is the owner decision to keep personal keys in `.ard/config.local.yaml`. That decision belongs to #866 and does not change the scope of this stage.
- #868, #869 and #870 are sibling stage-3 issues that touch other screens in the same package. Landing them one after another will keep merge conflicts in keys.go small.
