---
role: engineer
status: done
attempt: 1
---
Adds full screen (`f`) to the shared log preferences, a single layout calculation used by both the view 3 renderer and the log-size helper, and the new `esc` order. The plan has eight steps, goldens at 80, 120 and 160 columns, and job and scanner page cases. Size M to L, risk medium because the view 3 layout and key dispatch change.

## Open issues
- Other open issues (#971, #946) also edit internal/ui and docs/proposal.md, so merge conflicts are possible.
- Typing and the active filter in the `esc` order arrive with part 4; the plan leaves a place for them.
- Whether full screen should stay on when the user leaves the Log tab is not specified; the plan keeps the shared state and shows the normal layout on other tabs.
