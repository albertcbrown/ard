---
role: engineer
status: done
attempt: 1
---
Refreshes the plan against main: the key map wiring from the first stage is already in place, so this moves the agents view, timeline and log-tab key handlers onto actions and makes the agents footer follow the map. Size S to M, risk low to medium.

## Open issues
- The log tab scrolls on the arrow keys only, while j and k move the list, yet one `move_down` action binds both. The plan keeps defaults identical with a single rule (named keys scroll the log), which leaves one non-literal key test. A maintainer may prefer separate log scroll actions, but those would conflict with `move_down` in the same screen.
- `keys.go` is also edited by the sibling issues for the issue list, issue detail, job and scanner screens, so they should land one at a time.
