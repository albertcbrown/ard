---
role: engineer
status: done
attempt: 1
---
Fixes the five unchecked-error findings in the reaper package's test files by explicitly discarding Close errors in teardown and returning the RemoveAll error from the fake executor's cleanup. Size S, risk low.

## Open issues
- Issues 1033 and 1034 have the same kind of finding in other packages; using the same idiom there keeps them consistent.
