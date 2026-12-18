---
role: engineer
status: done
attempt: 1
---
Re-checked the existing plan against current main and kept it. It records the merged main tip on the worker result. Close-out's collect step then skips `.ard/<n>/` paths whose content equals main's at that tip, and logs `closeout.main_paths_skipped`. Real worker edits are still judged as today. The plan adds table-driven closeout tests, a worker conflict-round test and a proposal note. Size M, risk medium because it loosens a security guard.

## Open issues
- The guard only lists paths under `.ard/<n>/`, so "another protected path" is covered as other role-owned files in that directory.
- A worker edit to plan.md that differs from main is still checked against the job's base, so it may be denied. This is the conservative reading.
- Issues 1226, 1228, 1229 and 1234 also edit docs/proposal.md, so expect a merge conflict there.
