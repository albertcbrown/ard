# Plan for #1373

## Implementation

### Steps
1. `internal/config/types.go`, `load.go`, `raw.go`, `render.go`, `defaults.go` (existing): add optional worker-role key `size_budget:` (map with `S`, `M`, `L` positive ints) next to `DiffWarnLines`/`DiffMaxLines`. New field `SizeBudget map[string]int` on the role. Defaults S 200, M 800, L = role `DiffMaxLines` (when L is unset). Validate each value is >= 1 and no larger than `DiffMaxLines`; error via the existing `*Error{File, Key, Msg}` pattern used at `load.go:503`. Render it in `render.go` (`omitempty`). Reason: configurable override.
2. `internal/closeout/rolefile.go` (existing): add optional `files:` list to the raw frontmatter struct (next to `Areas`, line ~233), to `RoleFile` (~105), to the type-check switch (~871, sequence of strings), and parse with a new `filesOf` modelled on `areasOf` (~602): max 50 entries, each at most 200 bytes, no leading `/`, no `..`, doublestar-valid glob (`github.com/bmatcuk/doublestar/v4`); a bad entry is `malformed`. Allowed only for triage:engineer (extend the check at ~400). Add `Files []string` to the plan record (`internal/closeout/plan.go:92`, `json:",omitempty"`), copy it in `prepare.go:177`, and add `Files` to `Assessment` and `TriageOf` (`network.go:184-206`). Check the escalation key in `internal/triage/escalate.go:48` still compiles (it ignores Files).
3. `internal/worker/budget.go` (new) with pure functions, no I/O:
   - `func Budget(size string, roleCap int, override map[string]int) int`: S/M from override or 200/800; L and missing/unknown/XL size fall back to `roleCap` (the L override, if set, otherwise `DiffMaxLines`).
   - `type Scope struct { Size string; Lines, Budget int; Outside []string; Over bool; Hold bool }` and `func CheckScope(size string, files []string, changed []Change, prLines, roleCap int, override map[string]int) Scope`. Over means lines > budget; Hold means lines > 2*budget (hold applies only when a size was given and lines are still <= `DiffMaxLines`; above the hard cap the existing hold already fires). Outside lists changed, non-deleted-or-deleted paths matching no `files:` glob, excluding tests (`*_test.go`, `testdata/`, `test/`, `tests/`) and docs (`docs/`, `*.md`), capped at 20 names with "and N more". Empty `files:` means no outside listing. Never a hard block.
   - Note text: `larger than planned (S, 640 lines, budget 200)`; contains no issue content.
4. `internal/worker/run.go` (~757) and `cleanmerge.go` (~57): after `Check`, when no hold and the plan assessment is available (`closeout.TriageOf`; look at how the job gets the store, else pass the assessment into `job`), call `CheckScope`. On `Hold`, call `jb.finishWithPR(ctx, s, "diff guard: over_plan_budget: ...", ...)` with a reason that keeps the `diffGuardPrefix`. Otherwise set new `jb.scope` and log `worker.over_budget`. Latest round decides, as for `jb.large`.
5. `internal/closeout/worker.go` (~40, ~143) and `internal/worker/run.go` (~1057), `pr.go` (~75): add `Scope` note and `Outside` list to the worker result; render in the PR body and the close-out comment like `Large`, sanitized. Write the `scope` input file for reviewers: find where reviewer inputs under `.ard-input/<n>/` are staged (search reviewer round setup in `internal/worker` / `internal/reviewer*`) and add `scope.md` there with the note and the outside-plan files, untrusted-data header like the other input files. No new label.
6. `internal/snapshot/blocking.go`: add `BlockOverPlanBudget = "over_plan_budget"` to the consts and the `Glossary` (order after `BlockDiffGuard`), text "the change is over twice its planned size", clear "split the change or re-plan with a larger size". In `Blocking` (~93) match a fail reason containing `over_plan_budget` before the generic `diff guard` match. Update `blocking_test.go` and the help screen golden files.
7. Changed lines next to each PR: add `ChangedLines int` to the PR rows of the snapshot (find the PR fact struct in `internal/snapshot`), fill it from the worker close-out record or the GitHub PR additions+deletions the snapshot already reads (check before adding an API call; reuse existing data only), show it in `internal/digest/render.go` and the command-center PR rows (`internal/ui`). Regenerate `internal/ui/testdata/*.golden` using the repository's golden update flag (look in `internal/ui` tests, e.g. `-update`).
8. Prompt template: edit the embedded `internal/roles/triage/engineer/` prompt to mention optional `files:` (globs expected to be touched, tests and docs excluded) and the size scale. Do NOT edit `.ard/triage/engineer/prompt.txt` (agents may not); a maintainer must sync it. Check `internal/starterdrift` tests still pass.
9. Docs, same PR: `docs/proposal.md` (diff guard paragraph ~386, triage engineer ~295, config keys ~567, worker ~394), `docs/site/configuration.md` (`size_budget`, near line 180), `docs/site/labels.md`/`troubleshooting.md` if they list blocking reasons, `docs/site/command-center` for the new column.

### Network inputs
None.

### Test plan
Command: `make lint test`.
- `internal/worker/budget_test.go` (new), table tests:
  - budget by size: S→200, M→800, L→role cap, with cap 3000 and cap 1000.
  - override: `size_budget: {S: 100}` gives 100; M stays 800; L override 1500.
  - missing size and unknown size ("huge", XL): fall back to role cap.
  - over budget below 2x: `Over` true, `Hold` false, note `larger than planned (S, 640 lines, budget 200)` shape; exactly at budget: not over; exactly 2x: not held; 2x+1: held.
  - above the role cap: not handled here (existing hold wins).
  - files-outside-plan: globs `internal/worker/**`; changed `internal/ui/x.go` listed; `internal/ui/x_test.go`, `docs/a.md`, `testdata/f` not listed; no `files:` means none listed; cap at 20 with "and N more".
- `internal/config/load_test.go`: defaults (nil map), explicit values, zero/negative error, value above `diff_max_lines` error, render round trip.
- `internal/closeout/assess_test.go` / rolefile tests: `files:` valid, too many, absolute, `..`, non-string, on a non-engineer role (malformed); `TriageOf` returns Files.
- `internal/worker/loop_test.go`: S plan with 640 lines goes ahead, PR body carries the note and the `scope` input exists; 2x+ holds with `over_plan_budget`; no plan record behaves exactly as before.
- `internal/snapshot/blocking_test.go`: reason maps to `over_plan_budget`, before `diff-guard`.
- digest and ui render tests and goldens show the changed lines.
- Failure cases: guard reject or hard cap still hold first; a fix round that shrinks the PR drops the note.

### Risk
Medium. Touches the worker guard path (every worker PR), the role-file parser (a malformed `files:` would fail triage close-outs, so keep it strict but lenient on omission), config schema, and UI goldens. No protected paths from `merge.protected_paths` are touched in code. No migration, no concurrency changes; the planned size is untrusted-derived input but only tightens or annotates, and never loosens an existing guard.

### Size
L. Files: `internal/config/{types,load,raw,render,defaults}.go` and `load_test.go`; `internal/closeout/{rolefile,plan,prepare,network,worker}.go` and tests; `internal/worker/{budget,run,cleanmerge,pr}.go` with `budget_test.go`, `loop_test.go`; `internal/snapshot/blocking.go` and test, plus the PR-row snapshot code; `internal/digest/render.go`; `internal/ui` view code and goldens; `internal/roles/triage/engineer/` prompt template; `docs/proposal.md`, `docs/site/configuration.md` and related site pages.
