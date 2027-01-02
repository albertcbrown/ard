---
role: engineer
status: done
attempt: 1
size: S
risk: low
blocked_by: [{issue: 1438, kind: overlap, why: "both edit internal/operator/feed.go helper and feed_test.go; its tests may already cover the helper"}]
---
Adds a test-only change in internal/operator/feed_test.go that makes the store fail on open so the feed's error-reporting helper runs, covering redaction, deduplication, withholding and recovery. Size S, risk low.

## Open issues
- Issue 1438 changes the same helper and adds feed tests that may already clear this finding; after it lands, re-check coverage and trim any duplicate cases.
- Issue 1431 also edits feed_test.go; the new helper type has a distinct name to avoid clashes.
