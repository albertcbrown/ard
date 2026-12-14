---
role: engineer
status: done
attempt: 1
---
Adds an `m` key that inserts a visible marker line at the end of a live log (Log tab and job page), so a reader can find what came after it. Marks are stored by entry sequence outside the log entries, pruned when their entry is trimmed, dropped on job switch, and a toast is shown on finished logs.

## Changes
- Keymap: new `mark` action for the Log screen.
- internal/ui/logview.go: `logMarks` (dedup, cap 50, prune), `insertMarks`, `markKey`; a mark whose entry a filter hides now moves to the nearest earlier visible line (or the top) instead of vanishing.
- logtab.go, jobpage.go, model.go: mark state, cache key, pruning after tail merge, reset on job switch.
- scannerpage.go: `m` shows a toast that marks are for live job logs only.
- help.go and docs/proposal.md: document `m`.
- Tests and goldens in internal/ui (logmarks_test.go).

## Testing
Ran `go test ./internal/ui ./internal/keymap ./internal/docscheck`, `go vet ./internal/ui` and `gofmt -l internal/ui`; all pass. New or changed tests: TestMarkWithFilter (mark kept under a filter, and in raw mode), TestMarkPrunedOnTrim (now driven through the real load path), TestMarkJobPagePrunedOnTrim.

## Review findings
- logmarks_test.go:1 (filter test missing, mark lost when filtered): fixed: added TestMarkWithFilter and changed insertMarks to attach such marks to the nearest earlier visible entry.
- logmarks_test.go:78 (trim test bypassed production prune): fixed: the test now drives the trim through `load`; added a job page prune test.
- logmarks_test.go:128 (dead test code): not changed: the current file has no empty loop or unused assignment in TestMarkGoldens, and the job page test uses both `al` and `m2`.
- keys_remap_test.go:81 (info): no change needed.

## Open issues
None.
