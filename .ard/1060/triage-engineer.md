---
role: engineer
status: done
attempt: 1
---
Refreshed the plan against main: the unchecked Close and Release errors in internal/servecmd are discarded explicitly with `_ =`, and the `logs:` stderr line is unchanged. Size S, risk low.

## Open issues
- The scannerinfo.go finding moved to about line 254 after the earlier overlapping issue landed; the plan was updated.
- Issue #1059 is another errcheck issue for the same package; the worker should rebase if it lands first.
