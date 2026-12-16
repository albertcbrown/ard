---
role: engineer
status: done
attempt: 1
---
Records the merged main tip on the worker result and makes close-out's collect step skip `.ard/<n>/` paths whose content equals main's at that tip, logging `closeout.main_paths_skipped`. Real worker edits are still judged as today. Includes table-driven closeout tests, a worker conflict-round test and a proposal note. Size M, risk medium because it loosens a security guard.

## Open issues
- The guard lists only paths under `.ard/<n>/`, so the issue's "another protected path" is covered as other role-owned files in that directory.
- Plan.md edits that differ from main are still checked against the job's base, so a worker plan edit after main changed plan.md may be denied; this is the conservative reading of the issue.
- Open issues 1226, 1228 and 1229 also edit docs/proposal.md, so expect a merge conflict there.
