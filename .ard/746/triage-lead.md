---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This adds a refresh label to the command center header that shows the issues loop's interval and the age of the last refresh, with narrow-width and ASCII fallbacks. Following the owner's later decision in the comments, the label goes on view 6 (Issue list), not view 2. Both dependencies appear to have landed on main: view 6 exists and the `issues` loop interval is in the config defaults. So the issue can go straight to the engineer.

## Routing
- triage:engineer: plans the pure label function, where the label goes on view 6's header, the width fallbacks, regenerating the goldens and updating `docs/proposal.md`.
- worker engineer: a UI change in `internal/ui` with table tests, golden updates and a docs edit.

## Open issues
- The owner's comment moves the label from view 2 to view 6's header. The plan should follow the comment, not the issue body's placement section. That also means the view-2 `stages-*` goldens should not change, but the view-6 goldens will.
- The body leaves open whether view 1 also shows the label. The engineer should leave view 1 unchanged unless a maintainer says otherwise.
- Only the engineer triage role exists, so no product, design or docs triage roles were requested. The docs update is part of the engineer's plan.
