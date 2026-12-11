---
role: engineer
status: done
attempt: 1
---
Adds one multi-period spend query and an earliest-record lookup to the state store, fills 24h/7d/30d figures in the snapshot, and rebuilds the Budget & limits box in internal/ui with S/M/L layouts, live reset countdowns and API-key/no-reading text. Size L, risk medium because the state-source interface changes and many goldens are regenerated.

## Open issues
- "Today" keeps the UTC day boundary because the display time zone work is not on main yet; switch to its helper once it lands.
- The Jobs box title still shows the session total. Removing it, and the per-role split, belongs to the companion Jobs issue, so a number can appear in both boxes until that lands.
- The snapshot may not say whether every agent role is kimi. If not, `n/a (API key)` is keyed on the auth mode only, and the worker should note it.
- Threshold-based colouring needs numeric thresholds in the snapshot. The plan colours by status and blocks only.
