---
role: engineer
status: done
attempt: 1
---
Adds one shared remaining-time formatter in internal/ui, a past-median field on the snapshot ETA for the overdue case, and switches the dashboard, master-detail, calm, detail and stages ETAs to it. Tests, regenerated goldens with a fixed clock, and the proposal wording are included. Size L, risk low.

## Open issues
- Stages view (internal/ui/stages.go) also prints a UTC ETA but is not in the issue's list; the plan converts it for consistency.
- The absolute-time suffix is shown only on the detail page; list and panel views have no room.
- Check whether #737 has already added a duration helper before creating internal/ui/eta.go.
