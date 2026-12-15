# Plan for #1157

## Implementation

### Steps
1. `internal/controller/outcome_test.go` (existing, package `controller`): add `TestOutcomeSetQueue`. Use `var r OutcomeRecorder`, `end := r.Begin()`, `r.SetQueue([]QueueItem{{Number: 7, Position: 1}, {Number: 9, Position: 2}})`, mutate the input slice, `end(nil)`, then check `r.Outcome().Queue` equals the original two items (proves the copy and the order). Also call `SetQueue(nil)` in a second tick and check `Queue` is empty. Reason: the finding needs a test that names `SetQueue`. Imports already there; add `reflect` or compare by index.
2. `internal/controller/approvals_test.go` (existing): add table-driven `TestOwners` calling `Owners(github.Issue{...})` with labels built by `labels.Request`, `labels.Running`, `labels.Done`, `labels.Changes` and `labels.Pending` (add imports `internal/github` and `internal/labels` if missing). Cases: pending label gives `[triage]`; triage request gives `[triage]`; worker request gives `[workers]`; review request gives `[reviewers]`; review changes gives `[reviewers reviewfix]`; pending plus triage request gives `[triage]` once (dedupe); no labels on an issue gives `[triage]`; no labels with `IsPR: true` gives `[reviewers]`; an unrelated label such as `bug` gives the default `[triage]`. Compare with `slices.Equal`.
3. `internal/controller/approvals_test.go`: add `TestHasStage` only if `hasStage` still exists on main when the worker starts (issue 1149 plans to delete it as unused; check with `grep -n "func hasStage" internal/controller/approvals.go`). If present: table cases: matching stage label gives true; a label of another stage gives false; a non-role label gives false; empty list gives false. If it was already deleted, skip this step and note in the PR that that finding is resolved by removal.
4. Run `gofmt -l internal/controller` and `go test ./internal/controller/ -run 'SetQueue|Owners|HasStage' -v`, then `make lint test`. Optionally confirm coverage with `go test -coverpkg=./... ./internal/controller/`.

### Network inputs
None.

### Test plan
- `TestOutcomeSetQueue` (outcome_test.go): queue of two items returns in order and is a copy; nil queue clears it.
- `TestOwners` (approvals_test.go): the table in step 2. Expected results as listed; edge cases are dedupe and the empty-label defaults for issue and PR.
- `TestHasStage` (approvals_test.go): the table in step 3, if the function still exists.
- Command: `make test` (or `go test ./internal/controller/`). No network.

### Risk
Low. Test-only changes in `internal/controller`; no production code, protected paths, interfaces or migrations touched. Only overlap is with issue 1149 over `hasStage`.

### Size
S (about 100 changed lines). Files: `internal/controller/outcome_test.go`, `internal/controller/approvals_test.go`.
