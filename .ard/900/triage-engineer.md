---
role: engineer
status: done
attempt: 1
---
Adds a full per-issue job query to the state store and the job source, carries the author and PR through the issues cache, snapshot and open-issue data, and exposes closed-issue facts with an out-of-window check. It adds no new GitHub calls and changes no layout. Size M, risk low.

## Open issues
- The job source interface gains a method, so every fake that implements it must be updated in the same change.
- Several of the later parts (B to E) rely on the new snapshot fields; the names chosen here (`ClosedIssues`, `OutsideWindow`) are a suggestion for the worker to keep stable.
