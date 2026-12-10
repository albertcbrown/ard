---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This slice of the command-center work from issue 664 adds view 4, the timeline, to the `ard serve` terminal UI. The view has three time-based panels: loop tick diamonds over the next ten minutes, a Gantt chart of the pods against a "now" line, and an eight-hour horizon of limit and budget resets. Its layout changes at three width breakpoints, and it needs an ASCII fallback for glyphs and goldens at three sizes. The frame, view switcher, countdown, cost/ETA and issue-state data it builds on are already merged on main (#686, #687, #688, #689), so the work can start now. It stays mostly in `internal/ui`, so the engineer plans it and the engineer worker builds it.

## Routing
- triage:engineer: implementation steps for the three timeline panels, the breakpoints, `j`/`k`/`enter` handling, and the golden and key tests at 80x24, 120x40 and 160x45 with idle and busy fixtures. This repository has no other triage roles.
- worker engineer: a terminal UI code change with golden tests, mainly in `internal/ui`.

## Open issues
- Views 1 to 3 (issues 670, 671 and 672) are being built at the same time in the same package. Their pull requests may conflict with this one in the view registration and shared helpers, so they may need to merge one after another.
- The horizon panel shows limit resets and when paused work resumes. If the snapshot does not yet expose the limit windows (five_hour, seven_day) or paused-work resume times, the plan should either read them from existing data or say which rows the view leaves out. It should not grow the data layer beyond this slice.
