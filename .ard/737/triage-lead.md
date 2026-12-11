---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Shrinks the Dashboard's Next tick box in the terminal UI to one aligned line per loop. The progress bar goes, a live countdown replaces it, and loop rows share one column layout with the scanner sub-table. The change stays inside the internal/ui package plus a docs/proposal.md update, so the engineer plan is enough. engineer is the only triage role this repository has.

## Routing
- triage:engineer: steps for the shared layout helper, the countdown formatter computed at render time, removing the bar helpers, the table tests and golden regeneration.
- worker engineer: UI code change with unit tests, regenerated goldens and the docs/proposal.md update.

## Open issues
- The owner's comment of 2026-12-10 replaces the duration format in the issue body: use space-separated values (6s, 1m 4s, 2h 5m, 1d 3h), not 4m05s/3h12m/2d. The test cases in the body need to follow the new format.
- That comment also asks for one formatter shared with #738. If #738 lands first, this change should reuse its formatter. If this one lands first, it should add the formatter in a form #738 can reuse. Either way, the two PRs may conflict.
- No product-manager, designer or documentation-planner role exists, so the engineer plan has to cover the user-visible layout and the docs update.
