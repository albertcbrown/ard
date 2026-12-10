---
role: engineer
status: done
attempt: 1
---
Makes the committer accept a merge parent that is an older ancestor of main when none of the declared files changed on main, re-merging onto the new tip, and returns a new conflict-wrapping error when main touched a declared file. Size M, risk medium because the check protects against silently reverting upstream changes.

## Open issues
- The issue offers two recoveries; the plan picks the re-merge, with a conflict error in the overlap case. Retrying as a transient failure was not chosen, because a retry would re-run the whole agent job.
- The overlap case ends the job with a hold and no `executor:failed`. The worker should confirm in the merger and reviewfix code that this leads to a new conflict round. It counts toward `max_review_rounds`.
- docs/proposal.md describes the lane as refusing unless main equals the merge parent. That text needs updating with the change.
- Issue #684 also edits internal/committer/merge.go, so the two branches may conflict.
