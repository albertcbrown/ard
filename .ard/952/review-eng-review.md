---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change only edits `docs/site/operations.md`. It follows plan.md and matches the code I checked. Approved.

## Checks
- Lint: no lint run, because the change is docs only and adds no code.
- Diff coverage: skipped; the change adds no code lines.
- I compared these claims with the code and they match:
  - The loop list matches `knownLoops` in `internal/servecmd/serve.go`.
  - The disk thresholds of 2 GiB and 3 GiB match `internal/hoststat/diskgate.go`.
  - `LabelsSync` is wired in `cmd/ard/main.go`.
- The in-page anchors `#job-slots` and `#the-daily-digest` point at headings added in this change.
- I did not run `mkdocs build --strict`.
