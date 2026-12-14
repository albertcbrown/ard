---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported three unchecked error returns in the merger package's test harness: two in cleanup functions and one in a log write. The fix is small and only touches a test file, so the engineer alone plans it and the engineer worker applies it.

## Routing
- triage:engineer: choose how each unchecked return is handled in the test harness and confirm that make lint test passes.
- worker engineer: test-only change in internal/merger/harness_test.go.

## Open issues
- Similar errcheck findings are open for other packages in #1034 and #1035. They are separate scanner groups and can proceed independently, but using the same handling style across all three would keep things consistent.
