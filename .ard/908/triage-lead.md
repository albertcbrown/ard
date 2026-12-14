---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Part 2 of the log-controls split: a session-wide wrap toggle and sideways scrolling for the shared log viewport. Part 1, which added that viewport, has already landed on main (#961), so this can start now. The design is already reviewed, and engineer is the only triage role this repository defines, so the engineer plans it alone.

## Routing
- triage:engineer: plan the wrap state on the Model, horizontal offset with a fixed prefix and wide-rune padding, the line-cache key change, the indicator, key map registration, goldens and docs/proposal.md updates on top of the viewport in internal/ui/logview.go.
- worker engineer: Go UI change in internal/ui with golden and key tests.

## Open issues
- The default wrap mode stays today's mixed behaviour until the owner picks one. The plan should keep it easy to change.
- #963 and #959 also touch internal/ui/keys.go and help.go, so merges with them may conflict.
