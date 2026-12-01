---
role: engineer
status: done
attempt: 1
---
Adds doc comments to the three flagged exported methods on the live effects type in internal/effects/live.go, each starting with the method's name. Size S, risk low, since only comments change.

## Open issues
- Other exported methods in the same file also lack doc comments. The plan leaves them out to match the scanner's three findings, unless a maintainer widens the scope.
