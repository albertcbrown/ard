---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A missing-tests scanner finding: the unexported error-reporting helper of the operator feed (internal/operator/feed.go) is not executed by any test. The fix is test-only, inside one package, with no user-visible or documented behaviour change, so only the engineer needs to plan it.

## Routing
- triage:engineer: choose a test that drives the feed into a store error so the helper runs, and settle ordering with the overlapping open issues below.
- worker engineer: add the unit test in internal/operator/feed_test.go.

## Open issues
- Strong overlap with #1438: its plan changes this helper's signature (adds a context argument) and adds feed tests that make the store fail with a live context, which would execute the helper and likely clear this finding on their own. The engineer should consider a dependency on #1438, or confirm after it lands whether this issue still needs work.
- #1431 (another missing-tests issue for the same package) also plans edits to internal/operator/feed_test.go; new tests should be appended without clashing helpers.
