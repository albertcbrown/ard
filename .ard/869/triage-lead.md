---
role: lead
status: blocked
attempt: 1
---
This stage moves the key handlers for the issue list (view 6) and the issue detail page in internal/ui onto named actions. It needs the action registry from stage 1 (#865) and the loaded keyboard map from stage 2 (#866). Neither is in the tree yet: no Go file under internal mentions a keyboard map or keymap. So the work cannot start.

## Routing
None. Once this is unblocked, the expected routing is triage:engineer with worker engineer. The work is a refactor inside internal/ui with UI tests, and #795 already settles its design.

## Open issues
- Waits for #865 (action registry and key parsing) and #866 (keyboard config block and the local config file) to merge.
- #867, #868 and #870 are sibling stage-3 issues in the same package. They all touch handleKey in internal/ui/keys.go, so landing them one after another will keep merge conflicts small.
