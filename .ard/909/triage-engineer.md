---
role: engineer
status: done
attempt: 1
---
Refreshed the plan against main: it adds full screen (`f`) to the shared log preferences, gives view 3 one layout calculation so the log works below 100 columns, and sets the `esc` order. Eight steps with goldens at 80, 120 and 160 columns and on the job and scanner pages. Size M to L, risk medium because the view 3 layout and key dispatch change.

## Open issues
- #972 also edits docs/proposal.md, so merge conflicts are possible.
- Typing and the active filter in the `esc` order arrive with part 4; the plan leaves a place for them.
- Whether full screen should persist when the user leaves the Log tab is not specified; the plan keeps the shared state and shows the normal layout on other tabs.
