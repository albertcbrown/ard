---
role: engineer
status: done
attempt: 1
---
Adds a full-screen issue drill-in to the `ard serve` UI: a new pure renderer in `internal/ui`, `enter` and `esc` handling that restores the view and selection, sanitised text, and goldens at 80x24 and 160x45 for the six fixtures. Size L, risk low.

## Open issues
- The snapshot holds no comment text and must not call GitHub, so "what ard said" is built from the stored close-out reason and blocking text, not the posted comment. Quoting the real comment needs a cached field filled elsewhere; a maintainer should decide.
- The snapshot has no label timestamps or PR links per issue, so those are shown only where present (plan URL from the approval queue, PR from holds).
- Views 1 to 4 are not all on main; the plan leaves one `openDetail` hook for them.
- Step 4 of the plan leaves the behaviour of view keys inside the drill-in to the worker, pinned by the goldens.
