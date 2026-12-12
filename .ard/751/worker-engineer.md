---
role: engineer
status: done
attempt: 1
---
Replaces the Jobs box's session total with a per-role table (session jobs with failures, and spend for session, 24 h, 7 d and 30 d), fed by a new `SessionJobs` snapshot field. Running jobs appear only in Running, and enter on Jobs is inert.

## Changes
- internal/snapshot: `StateSource.CountEndedSince`, `RoleJobs` and `Snapshot.SessionJobs`, filled once per Take for the session window.
- internal/ui: width/height-adaptive `jobsRows`, `N jobs` title, Jobs made inert in focus handling; tests and goldens updated.
- docs/proposal.md: view 1 paragraph describes the Jobs table.

## Conflicts
- docs/proposal.md: kept this branch's Jobs text and took main's new Next tick box description; kept "Jobs has nothing to open yet" instead of main's "Running and Jobs open the job's issue".
- Five 160x45 and 200x60 goldens (busy, idle, runnow-scanners): regenerated with `-update` on the merged code, so they carry both main's Next tick layout and the new Jobs table.

## Testing
Ran `go test ./internal/ui ./internal/snapshot ./internal/servecmd` after the merge; all pass. The goldens were regenerated and the busy 200x60 one inspected by eye. No conflict markers remain. I did not run the full `./...` suite or the linter here.

## Open issues
None.
