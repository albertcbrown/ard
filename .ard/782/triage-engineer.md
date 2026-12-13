---
role: engineer
status: done
attempt: 1
---
Adds a rolling 24-hour finished-work set to the snapshot, measured from the snapshot time. The Done column and the narrow strip label are renamed, and cards show a relative finish time and cost. Budget "today" is left unchanged. Tests, regenerated goldens and the proposal update are included. Size M, risk low.

## Open issues
- The column today is built only from jobs whose latest run ended done. The closed-issue cache has no close time and no merged-PR source exists, so the plan keeps the jobs source and does not add the other two. The other owner decision (the one that narrows the column to issues closed as completed) has not landed, so a later change will need to swap the source.
- The shared formatter prints `2h 5m`, not `2h`, so cards read `2h 5m ago`. Say if the coarser `2h ago` is wanted, which would use the existing `waitedShort`.
