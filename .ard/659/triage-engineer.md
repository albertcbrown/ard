---
role: engineer
status: done
attempt: 1
---
Keeps the child helper's lock reachable in a package-level variable in the controller lock test, so garbage collection cannot release the flock early. The plan has two steps plus repeated runs, including with aggressive GC. Size S, risk low.

## Open issues
None.
