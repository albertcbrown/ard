---
role: engineer
status: done
attempt: 1
---
Shows held scanners and filed/unfiled counts in the command center. Each run now stores how many issues it created and how many findings it held back. The Next tick box gains an `open` column and a `full`/`cap` marker, and the scanner page gains Held, Filed and Backlog lines.

## Changes
- scannerdb: migration 0004 adds nullable `runs.created` and `runs.held`. `Run` gains `Created, Held *int`, and `RecordRun`/`scanRun` read and write them.
- scanner pipeline: `record` stores `res.Created` and `res.OverBudget` once the run reaches grouping, and NULL otherwise (backpressure, global cap, early failures). New exported `SyntheticOpen`.
- snapshot and servecmd: `ScannerView` gains `LastOutcome, MaxOpen, Open`. The open count comes from the mirror (open, non-PR, `ard:scanner:<name>`) plus synthetic issues under dry-run. `ScannerLast` returns the outcome too, and there is a new optional `ScannerSyntheticOpen` source.
- servecmd scanner info: fills the new facts through small pure helpers (`heldStreak`, `createdWindows`, `backlog`) and `held` per run row. `newScannerInfoSource` takes a scope function that supplies the open counts.
- ui: `open` column (dropped after `every`, before the name is shortened), `full`/`cap` in `warnStyle` in the `last` cell, Held/Filed/Backlog lines, `held N` in run rows, one help line.
- Goldens: four new ones; existing goldens change only by the new column and the scanner page's new always-present Filed/Backlog lines.
- Docs: proposal, command-center.md, and a "Held scanners" section in issue-and-job-pages.md.

## Testing
`make lint test` passes. New tests:
- Migration NULLs on old rows and a round trip of the counts.
- Pipeline: created=1/held=1 and created=1/held=2 for a budget of 1, and NULL on backpressure and global-cap drops.
- Snapshot open count and `LastOutcome`.
- Table tests for the held streak, 7d/30d created windows and backlog.
- UI layout width steps and the held marker.

## Open issues
- `ScannerFacts` also gains `GlobalOpen, GlobalMax`, beyond the plan, for the `open N/M across scanners` text on a global-cap hold.
- The scanner page's Held line shows the open count only on the line itself. An open count of `-` appears in the open column when `max_open` is unknown (0).
- The open count under dry-run is computed per scanner by loading its snapshot on each tick (global open includes synthetic issues for the current scanner only).
