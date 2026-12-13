---
role: lead
status: blocked
attempt: 1
---
This stage moves the key handlers for the issue list (view 6) and the issue detail page in internal/ui onto named actions. Stage 1 (#865) is now on main: the action registry is in internal/ui/keymap.go. Stage 2 (#866) is still open. It adds the `keyboard:` config block and `.ard/config.local.yaml`, and until it lands the config loader cannot load a keyboard map, so this work cannot start.

## Routing
None yet. Once #866 merges, the expected routing is triage:engineer with worker engineer. This stage is a refactor inside internal/ui with UI tests, and #795 already settles its design.

## Open issues
- Waits for #866 (the keyboard config block and the local config file) to merge.
- The issue body changed after the first triage. The only real change is the owner decision to keep personal keys in `.ard/config.local.yaml`. That decision belongs to #866 and does not change the scope of this stage.
- #900 (data for the issue detail page) also touches internal/ui. #867, #868 and #870 are sibling stage-3 issues in the same package. Landing them one after another will keep merge conflicts small.
