---
role: engineer
status: done
attempt: 1
---
Adds session, today and total cost figures, live per-job cost, median-based ETAs for running, queued and paused work, and a fix for the running-row issue/PR mapping, across the state store, the snapshot package and a minimal UI change. Size L, risk low to medium.

## Open issues
- The cause of the wrong issue number on review rows is not obvious from the code: the reviewer stores both the issue and the PR correctly, and the UI row prints only the issue. The plan has the worker reproduce it first with a test.
- The queued-work ETA needs each loop's interval, taken from the config's `Intervals`; the worker should confirm the loop-to-interval mapping.
