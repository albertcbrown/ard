---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This slice of the command-center work adds view 1, the dashboard grid, to the `ard serve` terminal UI. It has wide, two-column and narrow layouts, selection with j/k and enter, and goldens at three sizes. The frame, the view switcher and the countdown, issue-state and cost/ETA data it depends on have already landed on main (#686, #687, #688, #689). The change stays in `internal/ui`, so the engineer can plan and build it directly.

## Routing
- triage:engineer: plan the three breakpoint layouts (140+ columns, 100 to 139, below 100) built on the existing frame and `fit`. The plan also covers the status marks and colours, so that colour is never the only signal, the ASCII fallback when `LANG` is not UTF-8, j/k selection and enter-to-detail, and the idle and busy fixtures with goldens at 80x24, 120x40 and 160x45.
- worker engineer: Go change in `internal/ui` with golden and key tests. It is the only worker role.

## Open issues
- The target frames also show keys that act on things outside this slice: approve, open in browser, pause, pod +/-, wake loops, filter and log. The acceptance criteria only require j/k and enter, so the plan should keep any other key either already wired by the frame issue or shown only as a hint, and keep the PR to this slice.
- This repository has no product-manager, designer or documentation-planner triage role, so the engineer's plan also has to cover the user-visible layout and any docs note about it.
