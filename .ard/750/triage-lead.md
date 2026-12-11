---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This reworks the Dashboard's Budget & limits box. It gets one row per limit window with a live reset countdown, repo spend for session, 24h, 7d and 30d next to the daily cap, clear text for API-key and kimi setups, and S/M/L layouts with a fixed drop order. The request is clear and the owner has settled the open questions in the comments. It touches the state store (one multi-period spend query plus the earliest recorded time), the snapshot and internal/ui, so it goes to the engineer planner and then the engineer worker. engineer is the only triage role in this repository.

## Routing
- triage:engineer: plan the single-pass multi-period store query and the earliest-recorded-time lookup for the partial 30d figure. Also plan the new SpendView periods, the window labels, the countdown and stale-reset rules, the API-key and no-reading cases, the S/M/L layouts with their drop order, the status colouring and the paused title count. Cover the store, snapshot and UI table tests, the goldens with a new 200x60 size, and the docs/proposal.md update.
- worker engineer: code, tests and docs change across internal/state, internal/snapshot and internal/ui. It is the only worker role, and it has network access if needed.

## Open issues
- The shared duration formatter from #738 has landed on main, so the countdowns can reuse it. #737 (Next tick box) has a plan but has not landed yet. The planner should check whether the two touch the same dashboard code.
- The owner wants "today" to roll over at local midnight in the display time zone (#749). That work is planned but not merged. Until it lands, this change should keep the current UTC day boundary and use #749's helper once it exists. Otherwise the two PRs need to be ordered.
- Companion issue #751 (Jobs box per-role breakdown) shares the new per-role period query. Whichever lands first should provide that query.
