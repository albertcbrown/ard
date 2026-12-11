# Plan for #759

## Implementation

### Steps
1. `internal/ui/stages.go`: the card's `Worker` field already holds the bare role (`r.Role`, `q.Role`; see the field comment at line 36), so the #742 card format already drops the prefix for every card. What is missing is keeping the prefix when the stage is NOT the column's own stage (e.g. `scanner:cve` in Intake, unknown stage falling back to Work). Add (new) `func stageLabel(col int) string` returning `"triage"`, `"worker"`, `"review"`, `"merge"` for stIntake, stWork, stReview, stMerge, and `""` otherwise, next to `stageOf`; and (new) `func cardRole(stage, role string, col int) string` that returns `role` when `stage == stageLabel(col)`, else `stage + ":" + role` (just `role` when `stage` is empty or `role` is empty).
2. `internal/ui/stages.go`, running loop (~line 125): compute `i := stageOf(r.Stage)` before building the card and set `Worker: cardRole(r.Stage, r.Role, i)`. Placement still comes from `stageOf`, so the rule cannot drift.
3. `internal/ui/stages.go`, queued loop (~line 134): placement is its own check on `q.Class`. Extract it into (new) `func queuedStageOf(class string) int` (Review when class contains "review", else Work) and use it for both the column and `cardRole(q.Class, q.Role, i)`. Confirm what `Class.String()` returns (internal/snapshot/snapshot.go:428, the pool's class names, e.g. "host") before relying on it: a class that is not a stage name (such as `host`) keeps its prefix under this rule only if it is meant to be a stage; if the class is a slot class and not a stage, pass the stage by column instead (`stageLabel(i)`) so queued cards drop nothing wrongly. Decide from the real values and state it in the test.
4. Waiting-on-you, Done and PR-hold cards stay as they are (the role of the last job, no stage), which matches the existing format.
5. Regenerate goldens: `go test ./internal/ui -run TestStagesGolden -update` (check the flag name at stages_test.go:63), then review the `git diff` of `internal/ui/testdata/stages-*.golden`; only cards with a non-matching stage should change.
6. `docs/proposal.md` line 567 (view 2 card description): add after the `worker` explanation: the stage prefix is dropped when it is the column's own stage (`triage`, `worker`, `review`, `merge`) and kept otherwise (`scanner:cve` in Intake · triage, unknown stages placed in Work).

### Network inputs
None.

### Test plan
- New `TestCardRole` in `internal/ui/stages_test.go`, table of (stage, role, column) -> Worker: (triage, lead, Intake) -> `lead`; (worker, engineer, Work) -> `engineer`; (review, eng-review, Review) -> `eng-review`; (merge, merger, Merge) -> `merger`; (scanner, cve, Intake) -> `scanner:cve`; (unknown, x, Work fallback) -> `unknown:x`; (worker, engineer, Review) -> `worker:engineer`; empty role -> empty.
- New buildStages test: snapshot with a running scanner job and a running worker job; assert the cards' `Worker` in each column; one queued review card.
- Existing `TestCardRows`, `TestCardAlignment`, `TestStagesGolden` still pass; goldens regenerated.
- Command: `make lint test` (or `go test ./internal/ui/...`). No network.

### Risk
Low. Display only, inside `internal/ui`; no protected paths, interface, migration or concurrency. The only judgement is the queued-class mapping in step 3.

### Size
S to M (goldens add some diff lines). Files: internal/ui/stages.go, internal/ui/stages_test.go, internal/ui/testdata/stages-*.golden, docs/proposal.md.
