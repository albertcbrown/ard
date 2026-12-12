---
role: engineer
status: done
attempt: 1
---
Budget & limits box shows per-window limit readings with live reset countdowns and session, 24h, 7d and 30d spend next to today's cap. This round resolves the merge conflict with main in the proposal doc.

## Changes
- internal/state, internal/snapshot: rolling-period spend queries and snapshot fields (earlier rounds).
- internal/ui: new Budget & limits layout, tests and goldens (earlier rounds).
- docs/proposal.md: view 1 paragraph describes the new box.

## Conflicts
- docs/proposal.md: both sides edited the view 1 / view 2 paragraphs. Kept this branch's view 1 paragraph and main's newer view 2 paragraph (card layout text).

## Testing
Not re-run this round; only a documentation conflict was resolved and no markers remain.

## Open issues
- Low reviewer finding: the API-key detection in internal/ui/dashboard_limits.go is a string heuristic; not changed (non-blocking).
