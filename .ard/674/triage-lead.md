---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This slice of the command-center work from issue 664 adds view 5, the calm view, to the `ard serve` terminal UI. The view has a status sentence, a single "Do next" card for the oldest block, short waiting lists, and one-line summaries of the next ticks and the session cost. Its layout changes at three width breakpoints, and it needs an ASCII fallback for glyphs. The frame, view switcher, countdown, cost/ETA and issue-state data it depends on are already merged on main (#686, #687, #688, #689), so the work can start now. It stays mostly in `internal/ui`, so the engineer plans it and the engineer worker builds it.

## Routing
- triage:engineer: implementation steps for the status sentence, the Do next card, the waiting lists, the tick and cost lines, the three breakpoints, `j`/`k`/`enter` handling, and golden and key tests at 80x24, 120x40 and 160x45 with idle and busy fixtures. This repository has no other triage roles.
- worker engineer: a terminal UI code change with golden tests, mainly in `internal/ui`.

## Open issues
- Views 1 to 4 (issues 670 to 673) are being built at the same time in the same package. Their pull requests may conflict with this one in the view registration and in shared helpers such as the glyph fallback, so they may need to merge one after another.
- The design keeps the frame's status line and key bar, and the issue asks for the PR to stay within this slice. The plan should reuse the existing frame and data rather than grow them.
