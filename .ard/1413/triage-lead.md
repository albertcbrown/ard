---
role: lead
status: done
attempt: 1
next: [triage:product-manager, triage:designer, triage:documentation-planner, triage:engineer]
worker: engineer
---
This is stage 4 of the needs-human reports split from #1375. It adds a new "Waiting on you" command-center view with its own key, a detail pane, a dashboard badge and golden files. The change is user-visible and touches the keyboard map and documentation, so product, design and documentation planning come before the engineer writes the steps.

## Routing
- triage:product-manager: a new screen whose acceptance criteria come from #1375. This stage needs its own subset of those criteria.
- triage:designer: covers the new view's layout, the detail pane sections, the badge, key placement and behaviour at wide and narrow widths.
- triage:documentation-planner: adds a new key and view to the command-center and keys docs, and updates the proposal.
- triage:engineer: implementation steps in internal/keymap and internal/ui, golden files, and the dependency check on earlier stages.
- worker engineer: UI code change with golden tests and doc updates.

## Open issues
- This stage reads the four stored report parts (stage 2, #1411) and the shared ordering package that the digest also uses (stage 3, #1412). The engineer should confirm these dependencies so ard can link them. This issue should not start until both land.
- Issues #1378 and #1393 also edit internal/keymap, internal/ui and the keys docs, so the pull requests may conflict on key assignments and view numbers.
- Screen actions are out of scope here. They belong to stage 5 (#1414).
