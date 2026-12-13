---
role: lead
status: blocked
attempt: 1
---
This stage moves the global, dashboard, calm and header key handlers in internal/ui onto named actions. It relies on the action registry from #865 and the loaded keyboard map from #866. Both issues are still open, and the tree has neither of them yet, so this work cannot start.

## Routing
None. Once it is unblocked, the expected routing is triage:engineer with worker engineer. That stage is a refactor inside internal/ui with UI tests, and its design is already settled in #795.

## Open issues
- Waits for #865 (action registry and key parsing) and #866 (keyboard config block and the per-user file) to merge.
- #868, #869 and #870 are sibling stage-3 issues that touch other screens in the same package. Landing them one after another will keep merge conflicts in keys.go small.
