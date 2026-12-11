---
role: engineer
status: done
attempt: 1
---
Adds three small offline unit tests in internal/setupcmd, one each for Conversion.GoString, DefaultKeyPath and CreateApp. CreateApp is called with an already-cancelled context so it fails at the owner lookup without any network call, so no production refactor is needed. Size S, risk low.

## Open issues
None.
