# Plan for #672

## Implementation

### Steps
1. `internal/ui/masterdetail.go` (new): `renderMasterDetail(m Model, w, bodyH int) []string`. Builds rows from `m.snap.Open` (`snapshot.OpenIssue`: Number, Title, Labels, Block, Timeline, Closeout), `m.snap.Queue` (approve group), `m.snap.Pool.Waiting`/`PRHolds` (waiting group), `m.snap.Issues` (`IssueView`: state, jobs, cost; done group). New helper `groupIssues(s snapshot.Snapshot) []mdRow` returns rows in order: Needs you blocked, Needs you approve, Waiting, Done, each with mark (`!` `?` `~` `●` `+`), number, short reason, title. Every title/reason goes through `Clean`/`Trunc`; every output row through `fit`. Reason: the issue's frames are the layout spec.
2. Same file: a new `mdMarks(utf8 bool)` helper. `●` and box/bar glyphs (`┏┃▸▰▱╌`) fall back to ASCII (`*`, `+-|`, `>`, `#.`, `-`) when `LANG`/`LC_ALL`/`LC_CTYPE` do not contain `UTF-8`. Read the env once in `New` into a new `Model.ascii bool` field (`model.go`) so `Render` stays pure; tests set it directly.
3. Same file: layouts by `m.width`: `>=140` wide (list left ~62 cols with Running used/max and countdown bars below from `s.Pool` and `s.Ticks` via existing `countdown`; detail right); `100..139` two-column stack (list above, detail below); `<100` narrow (list, divider, 3-line summary of the selected issue, Next tick panel). Bars `▰▱` computed from `TickView.End`/`NextAt` with a guard for zero times.
4. Same file: `renderDetail(m, row, w, h)` with tabs Why, Plan, Jobs, Log, Labels (new `Model.tab int`, `Model.focusDetail bool` in `model.go`). Why: reason from `Block.Text`, "You do" from `Block.Clear` as numbered steps, ETA from `RunningJob.ETA`/`Queued`, timeline from `OpenIssue.Timeline`, cost from `IssueView.CostUSD`. Plan: plan URL from `QueueItem.PlanURL`. Jobs: `Timeline` with per-job cost. Log: matching `s.Events` by `#N`. Labels: `OpenIssue.Labels`.
5. `internal/ui/view.go`: in `Render`'s default branch call `renderMasterDetail` when `m.view == 3`; other views keep `renderBody`. Keep the approve confirm overlay working. Selection (`m.selected`) must index the grouped list: add `Model.sel()` mapping to the issue number, and update the `a` and `o` keys in `keys.go` to use it for view 3.
6. `internal/ui/keys.go`: in view 3, `j`/`k` move through the grouped rows (skip group headings), `enter` sets `focusDetail` (narrow: opens the full detail), `esc` returns focus to the list, `tab` while detail is focused is NOT taken (view switch stays on `tab`; tabs change with `h`/`l`... see Open issues in the role file). `R` and `l` shown in frames are out of scope unless a re-run action exists; render the hints only for keys that work.
7. `internal/ui/ui_test.go` + `testdata/`: add idle and busy fixtures and goldens at 80x24, 120x40, 160x45 for view 3 (`go test ./internal/ui -run TestGolden -update`, then review the diff). Existing goldens that render the default view 3 (`80x24`, `120x40`, `200x60`, `18x8` plus `-help`/`-approve`, `empty`, `approve`) will change since view 3 is the default; regenerate and review.
8. Docs: update `docs/proposal.md` only if it lists the view keys (it mentions views); add the key list to `helpText` in `view.go`.

### Network inputs
None.

### Test plan
Command: `make lint test` (`go test ./...`).
- TestGolden view3 idle/busy at 80x24, 120x40, 160x45 (`internal/ui/ui_test.go`): `checkFrame` row count/width, goldens match.
- TestMasterDetailGrouping: fixture with blocked, queued, waiting, done issues gives rows in group order with marks `! ? ~ +`.
- TestMasterDetailKeys: `j`/`k` clamp at ends and skip headings; `enter` focuses detail; `esc` returns.
- TestMasterDetailBreakpoints: widths 139/140 and 99/100 pick the right layout.
- TestMasterDetailASCII: `ascii=true` output has no ambiguous-width glyphs.
- Edge: empty snapshot, zero tick times, 500-char CJK titles (`stress`), 18x8 "too small", selected issue vanishing after a snapshot refresh.

### Risk
Medium. Pure UI code, no protected paths, no migrations. But view 3 is the default, so every existing golden changes (user-visible), and selection indexing now differs from `snap.Issues` for the `a`/`o` keys.

### Size
L. Files: `internal/ui/masterdetail.go` (new), `model.go`, `view.go`, `keys.go`, `ui_test.go`, new `masterdetail_test.go`, `testdata/*.golden`. Goldens dominate changed lines; stays under the worker block limit.
