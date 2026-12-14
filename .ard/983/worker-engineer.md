---
role: engineer
status: done
attempt: 1
---
Adds tests that execute the three functions the scanner reported as untested in internal/ui: `Model.WithRelated`, `blockerRow` and `Model.jobScrollBy`. No production code changes.

## Changes
- internal/ui/related_test.go: `TestWithRelated` (sets and clears the source, one load per issue, panel shows the loaded rows) and `TestBlockerRow` (table over `#N`, `repo#N` and no-`#` names, plus the snapshot-only path through `relatedRows`).
- internal/ui/jobpage_test.go: `TestJobScrollByRemappedKeys` remaps the ScreenLog scroll keys so the job page's own actions call `jobScrollBy`. It checks line and page scrolling, clamping at both ends, and a no-op outside the file view.

## Testing
Ran `go test ./internal/ui` with coverage: pass. `WithRelated`, `blockerRow` and `jobScrollBy` are each at 100%. gofmt and go vet are clean. I did not run `make lint test`.

## Open issues
None.
