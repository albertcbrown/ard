---
role: engineer
status: done
attempt: 1
---
Refreshes the plan against main now that the browser and actions part has landed. It adds three GitHub reads (blocking, parent, sub-issues) with fake support, a TTL-cached controller-side source called only when a detail page opens, blockers kept on closed issues, and a Related panel with a back stack and panel focus. Eleven steps, size L, risk medium.

## Open issues
- Open issues #907 and #872 also edit the keymap, help and docs/proposal.md; expect rebases.
- The REST paths for blocking, parent and sub-issues are assumed to mirror the blocked_by endpoint; the worker should confirm them against the GitHub docs (network is available to the worker).
