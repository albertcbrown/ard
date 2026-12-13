---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The Agents view's last column moves from a calendar-day window to a rolling 24-hour window, newest first, with a relative finish time and cost on each card. The column label, the narrow strip label and docs/proposal.md change too. This is a well-scoped change in the snapshot and UI packages, and the only triage role this repository has is engineer, so the engineer plans it and implements it.

## Routing
- triage:engineer: find every place that builds the column's "today" set (internal/snapshot issue views, internal/ui stages and view code). Then plan the switch to now-24h measured from the snapshot time, keeping the budget "today" logic unchanged, and plan the fixed-clock table tests and goldens.
- worker engineer: code change in internal/snapshot and internal/ui with tests and goldens, plus the docs/proposal.md view-2 update.

## Open issues
- A later owner comment ties this to #793, which narrows the column to issues closed as completed. If #793 lands first, the finished-jobs source should be dropped. The engineer should check which one has merged before planning the sources.
- The window is measured from the snapshot time. Day-based labels from the display-zone work in #749 still apply to budget only, so the plan should make sure no shared helper changes for both.
- No product-manager, designer or documentation-planner triage roles exist here, so the engineer's plan also covers the label wording and the docs update the issue asks for.
