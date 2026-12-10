---
role: engineer
status: done
attempt: 1
---
Reshapes the `ard serve` issue detail page so it shows the issue link, labels (`ard:` first), a cleaned, wrapped and scrollable description, and a selectable newest-first job table with start time, duration and cost. The snapshot now carries the issue body, filled from the open-issues cache.

## Changes
- `internal/snapshot`: `Body` on `CachedIssue` (capped at 16000 runes in the cache) and `OpenIssue`; `StartedAt` and `Duration` on `TimelineEntry` (duration is zero while a job runs).
- `internal/servecmd/snapshot.go`: `cachingReader` stores the issue body, so `internal/ui` still does not import `internal/github`.
- `internal/ui/detail.go`, `model.go`, `keys.go`, `view.go`: new Description panel (passes through `Clean`, with a scroll marker), labels sorted `ard:` first and cleaned, job table with a `▸` marker replacing the old Timeline panel. Keys: up/down select a job, pgup/pgdn and ctrl+u/ctrl+d scroll the description, `enter` is inert until part 3, `o` and `esc` are unchanged. Header, footer and help text updated.
- Goldens: the existing detail and help frames were regenerated; four new frames (long body and many jobs, at 80x24 and 120x40).

## Testing
Ran `go vet`, `gofmt -l` and `go test ./internal/...`; all pass. (Full `make test` was not run; `./internal/...` covers the changed packages.) Added `internal/ui/detail_page_test.go` (cleaned body and labels, `ard:` first, newest-first selection and clamping, description scroll, `o`, inert `enter`, `esc`, 18x8 and 80x24 edge cases, goldens) plus snapshot and servecmd tests for `Body`, `StartedAt` and `Duration`.

## Open issues
- Up/down now select jobs, so `j`/`k` alone move between blocked issues, as the plan suggests. A maintainer should confirm this.
- At 80x24 with many jobs the description panel is cut off, because the narrow layout puts Jobs before Description and gives it priority.
- The old Timeline panel (job causes and retry notes) was removed; the job table shows stage:role, status, start, duration and cost only.
