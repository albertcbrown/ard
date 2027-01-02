# Plan for #1444

## Implementation

### Steps
1. In `internal/closeout/allow_test.go` (package `closeout`, existing file), add `TestPlanSectionLines`, table-driven, calling `PlanSectionLines(plan []byte, heading string) []int` by name. Reason: the scanner finding is only that no test calls it. No production code changes.
2. Cases (all expectations are 1-based lines of the `## heading` line):
   - "first section": `"# Plan\n\n## Implementation\nx\n"`, heading `Implementation` → `[3]`.
   - "later section after others": `"## A\na\nb\n## B\nc\n"`, heading `B` → `[4]`.
   - "duplicate headings": `"## A\n## B\n## A\n"`, heading `A` → `[1, 3]`.
   - "no match": `"## A\n"`, heading `Z` → nil (`len(got)==0`).
   - "empty plan": `nil`, heading `A` → nil.
   - "heading inside fence ignored": `"## A\n```\n## B\n```\n"`, heading `B` → nil.
   - "CRLF line endings": `"## A\r\nx\r\n## B\r\n"`, heading `B` → `[3]`.
   - "no trailing newline": `"## A\nx\n## B"`, heading `B` → `[3]`.
   Compare with `slices.Equal` (or `reflect.DeepEqual`); check the file's existing imports first and reuse them. Confirm each expected value by running the test; if the function's real behaviour differs for a case, fix the expectation only if the behaviour is sensible, otherwise drop the case and report it.
3. Optionally add one assertion that `PlanSectionLines` line numbers agree with `PlanSection` counts (`len(lines) == count`) for the duplicate case.

### Network inputs
None.

### Test plan
- Command: `go test ./internal/closeout -run TestPlanSectionLines`, then `make lint test`.
- Cases are listed in step 2 (file `internal/closeout/allow_test.go`). Edge cases: duplicates, fences, CRLF, no trailing newline, empty input. The function cannot fail or return an error.

### Risk
Low. Test-only change, no protected paths, no public interface change. Issue #1410 also edits `internal/closeout/allow.go`; if it changes `PlanSectionLines`, a small follow-up may be needed.

### Size
S. Files touched: `internal/closeout/allow_test.go` (about 40 lines).
