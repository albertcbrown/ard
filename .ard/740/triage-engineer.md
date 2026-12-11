---
role: engineer
status: done
attempt: 1
---
Renames view 2 from Pods to Issues in the header label, lists the five view names in help, adds a view-2 bullet to the design doc and regenerates the affected goldens. Seven steps, with a header table test and a help test. Size S, risk low.

## Open issues
- The view-name array is in internal/ui/model.go at line 184, not line 165 as filed.
- The plan keeps the Dashboard's Issues box title and the PR-hold and queued-slot cards, as the issue proposes; the owner has not confirmed either.
