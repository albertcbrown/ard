---
role: engineer
status: done
attempt: 1
---
Adds three GitHub reads (blocking, parent, sub-issues) with fake support, a TTL-cached controller-side source that is called only when a detail page opens, blockers kept on closed issues, and a Related panel with a back stack and panel focus in the UI. Eleven steps, size L, risk medium because it widens the Reader interface and changes the cache.

## Open issues
- The plan depends on #903 (`openURL`, detail keys) and overlaps #902 and #871 in detail.go, keys.go, help.go and docs/proposal.md; land after #903 or expect rebases.
- The REST paths for blocking, parent and sub-issues are assumed to mirror the existing blocked_by endpoint; the worker should confirm them against the GitHub docs, since no network was used in planning.
