---
role: engineer
status: done
attempt: 1
---
Replaces the nolint directive on the first tick in one merger test with an explicit blank discard of its results. The first tick can legitimately error in the wantErr cases, so asserting nil would be wrong. Size S, risk low.

## Open issues
None.
