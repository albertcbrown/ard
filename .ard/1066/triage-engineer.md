---
role: engineer
status: done
attempt: 1
---
Fixes all 12 errcheck findings in the tarball package. Read-side and error-path closes are explicitly discarded with a comment, and the test setup calls now fail the test on error. Size S, risk low.

## Open issues
- The lead asked that Close errors on written files be returned. `writeFile` already returns the success-path Close error. Only the error-path closes, where another error is already being returned, are discarded.
