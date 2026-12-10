---
role: engineer
status: done
attempt: 1
---
Adds the Timeline view (view 4) in `internal/ui`: tick diamonds, a pod Gantt and an 8-hour horizon at three width breakpoints, with an ASCII glyph fallback, `j`/`k`/`enter` handling and goldens at 80x24, 120x40 and 160x45. Size L, risk low to medium.

## Open issues
- The snapshot has no CI or merge projections, no past "done" history per pod and no digest time, so the merger and CI rows, done marks and digest row are left out unless that data appears. Limit windows and paused-work resume times already exist and are used.
- The `W` wake key has no handler visible in the current key code, so only the hint is drawn.
- Views 1 to 3 are being built in the same files, so merge order may need care.
