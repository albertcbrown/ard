---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This stage is now unblocked. Stage 3a (#867) is on main as #922. The UI Model now has a key map field, a `WithKeyMap` method and an `act` helper in internal/ui/keys.go, and serve passes the loaded map through. The work moves the issue list and issue detail key handlers in internal/ui onto actions and adds remap UI tests. It goes back to the engineer for a plan.

## Routing
- triage:engineer: write the plan now that the wiring from #867 exists. It should move `issueListKey` (internal/ui/issuelist.go) and the issue detail arms in `handleKey` (internal/ui/keys.go) onto `m.act`, keep input mode, the filter bar and the y/N prompt keys fixed, and add the remap tests.
- worker engineer: refactor inside internal/ui with unit tests. The existing goldens must pass unchanged.

## Open issues
- Sibling #868 has a fresh plan that also edits internal/ui/keys.go, and #870 is still to come. Landing them one at a time keeps merge conflicts small.
- The earlier engineer note still applies: the filter bar has no registered actions. Treating it as fixed input mode fits the #795 design. If a maintainer wants `filter_bar` actions, that belongs in a separate issue.
