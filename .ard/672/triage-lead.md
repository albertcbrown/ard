---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This slice of the command-center work from issue 664 adds view 3, the master-detail view, to the `ard serve` terminal UI. It covers the grouped issue list, the Running and countdown panels, the tabbed detail pane, the three width breakpoints, an ASCII fallback for glyphs, and goldens at three sizes. It depends on the frame, countdown, issue-state and cost/ETA slices, which have all merged on main (#686, #687, #689, #688), so it can start now. The work stays mostly in `internal/ui`, so the engineer plans it and the engineer worker builds it.

## Routing
- triage:engineer: implementation steps for the view inside the existing frame and view switcher, the j/k and enter behaviour, and the golden tests at 80x24, 120x40 and 160x45 with idle and busy fixtures. This is the only triage role in this repository besides lead.
- worker engineer: a UI code change with golden and key tests.

## Open issues
- This repository has no product-manager, designer or documentation-planner triage role. The issue's frames stand in for the design. If the view changes documented keys or behaviour, the engineer's plan should include the docs update.
- The issue names this view as the default. Changing the default view is a user-visible behaviour change, and the plan should state it.
