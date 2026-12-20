---
role: engineer
status: done
attempt: 1
---
Adds creation time and an `Issue()` conversion to mirror items, caches the GitHub identity off the tick, makes `Tick` return early on an unloaded mirror, and makes `enabledAt` read the mirror through a new `All()` accessor. The plan has eight steps with tests for each part. Size M, risk medium.

## Open issues
- The issue text did not name an all-items accessor. `Candidates` returns open items only, so the plan adds `Mirror.All()` (also on `mirrortest.Live` and the `triage.Mirror` interface) to keep the old behaviour of counting closed issues.
- With an empty cached identity the first tick only starts the lookup. The plan wakes the loop afterwards to avoid a full interval of delay; a maintainer may drop the wake if unwanted.
