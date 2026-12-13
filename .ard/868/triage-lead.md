---
role: lead
status: blocked
attempt: 1
---
This stage moves the key handlers for the agents view, master-detail and the timeline/log tab in internal/ui onto named actions. It needs the action registry from #865 and the loaded keyboard map from #866. The tree has neither yet, so the work cannot start.

## Routing
None for now. Once it is unblocked, the expected routing is triage:engineer with worker engineer. The stage is a refactor inside internal/ui with UI tests, and #795 already settles its design.

## Open issues
- Waits for #865 (action registry) and #866 (keyboard config block and the per-user config.local.yaml) to merge.
- #867, #869 and #870 are sibling stage-3 issues that touch the same package. Landing them one at a time will keep merge conflicts small.
