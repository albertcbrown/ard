---
role: engineer
status: done
attempt: 1
---
Adds a per-issue diff budget derived from the triage plan's size and optional `files:` list, computed by the controller after the existing diff guard. Over budget adds a note and a reviewer input; over twice the budget (and under the role cap) holds for a human as `over_plan_budget`.

## Changes
- Config: worker-role `size_budget` (`S`, `M`, `L`; each 1 to `diff_max_lines`), validated, rendered, in `Keys()`.
- Role file and plan record: optional `files:` for triage:engineer (max 50 relative doublestar globs, no `..`); carried as `Plan.Globs` and `Assessment.Globs`.
- `internal/worker/budget.go`: `Budget`, `CheckScope`, note text, outside-plan listing (tests and docs excluded, 20 named); wired into the step guard and the clean-merge path. The latest round decides.
- Close-out: `WorkerResult` gains `Scope`, `Outside`, `Lines`; rendered in the PR body and issue comment. `ScopeOf`/`RenderScope` give reviewers a `scope.md` input; the reviewer store interface gains `CloseoutsOf`.
- Snapshot: `over_plan_budget` blocking reason, matched before the generic diff-guard reason.
- Digest: shipped rows show changed lines.
- Triage engineer prompt template (`internal/roles/triage/engineer/`), proposal and site docs; help goldens regenerated.

## Testing
`go vet ./...` and `go test` over all packages pass. New tests: `budget_test.go` (budget by size, override, missing and unknown size, 2x boundaries, outside listing and cap), config load errors for `size_budget`, `files:` parsing cases, and the blocking reason.

## Open issues
- Not done: changed lines in the command center (UI); the snapshot has no per-PR line count without an extra API call, so only the digest shows it.
- Not done: a worker loop test for the PR body note and the 2x hold (no plan record seam in the harness was explored); `CheckScope` and the note are unit tested.
- A size S plan at 640 lines is over 2x its budget (400), so it holds; the issue's example note is only a format.
- A maintainer must sync `.ard/triage/engineer/prompt.txt` with the embedded prompt by hand.
- I did not run `make lint`; used `go vet` and `gofmt`.
