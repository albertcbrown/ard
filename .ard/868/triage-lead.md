---
role: lead
status: blocked
attempt: 1
---
This stage moves the key handlers for the agents view, master-detail and the timeline/log tab in internal/ui onto named actions. Stage 1 (#865, the action registry in internal/ui/keymap.go) is now on main. Stage 2 (#866, the `keyboard:` config block and `.ard/config.local.yaml`) is still open, and the config loader cannot load a keyboard map yet, so this work cannot start.

## Routing
None for now. Once #866 merges, the expected routing is triage:engineer with worker engineer. The stage is a refactor inside internal/ui with UI tests, and #795 already settles its design.

## Open issues
- Waits for #866 (keyboard config block and the local config file) to merge.
- The issue body changed after the first triage. The only real change is the owner decision to keep personal keys in `.ard/config.local.yaml`. That decision belongs to #866 and does not change the scope of this stage.
- #867, #869 and #870 are sibling stage-3 issues that touch other screens in the same package. Landing them one after another will keep merge conflicts in internal/ui small.
