# Plan for #1445

## Implementation

### Steps
1. Edit `internal/labels/waiting_test.go` (existing file, package `labels`): add `func TestOutstandingTriage(t *testing.T)`, a table-driven test (fields `name string`, `ls []string`, `want []string`) that calls `OutstandingTriage` by name and compares with `slices.Equal` (add `"slices"` to the imports). It reads `internal/labels/waiting.go:15` and changes no production code.
2. Run `go test ./internal/labels/`, then `make lint test`.

### Network inputs
None.

### Test plan
File: `internal/labels/waiting_test.go`. Run `go test ./internal/labels/ -run 'TestOutstandingTriage|TestTriageWaiting'`, then `make lint test`.
- empty: `nil` gives an empty result (compare by length, so nil and empty both pass).
- lead pending: `{Pending}` gives `["lead"]`.
- lead done: `{Pending, Done(StageTriage,"lead")}` gives empty.
- role request: `{Request(StageTriage,"architect")}` gives `["architect"]`.
- role done: `{Request(StageTriage,"architect"), Done(StageTriage,"architect")}` gives empty.
- label order: `{Request(StageTriage,"engineer"), Pending, Request(StageTriage,"architect")}` gives `["engineer","lead","architect"]`.
- duplicates: `{Pending, Pending, Request(StageTriage,"architect"), Request(StageTriage,"architect")}` gives `["lead","architect"]`.
- mixed: one role done and another outstanding gives only the outstanding one.
- non-triage labels ignored: `{Waiting, Request(StageWorker,"engineer")}` gives empty (check that the worker-stage constant name exists in labels.go before using it).

### Risk
Low. The change only adds a test, touches no protected path, and changes no public interface. Issue #1431 names the labels package but doesn't call this function, so the two don't overlap.

### Size
S. Files touched: `internal/labels/waiting_test.go`.
