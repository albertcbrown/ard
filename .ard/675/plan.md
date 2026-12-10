# Plan for #675

## Implementation

### Steps
1. `internal/ui/detail.go` (new): pure renderer `renderDetail(m Model, bodyH int) []string` drawing the full-screen drill-in from `m.snap` only (no GitHub call). Panels, in order: header line (`ard › repo › #N  title`, via `Trunc`); "Why ard stopped" from `snapshot.OpenIssue.Block` (`Code`, `Text`) plus `Closeout` (`Phase`, `Status`, `Reason`) and the matching `snapshot.NeedsItem` (`Text`, `Clear`); "What ard said" (see step 2); "What you should do" as numbered steps built from `BlockReason.Clear` / `NeedsItem.Clear`, plus a "Then" line with the next tick (`snapshot.TickView.NextAt` of the claiming loop, via the existing `countdown` helper) and an ETA after acting (`snapshot.QueuedETA`/`QueuedETAView`, `?` when no median); "Labels" (`OpenIssue.Labels`); "Timeline" (`OpenIssue.Timeline`, oldest first, with `Cause`, `RetryOf`, cost); "Jobs & cost" (`OpenIssue.Timeline` rows plus lifetime from `IssueView.CostUSD`/`Period` and session cost from `snapshot.Snapshot.SessionFrom`/`Spend.Session`, `-` for nil, never `$0`); links (plan URL from the matching `snapshot.QueueItem.PlanURL`, PR from `PRHold.PR` and `Timeline` jobs' PR if available, built with `IssueURL`-style integer-only URLs). Lay out two columns at width >= 120 (as in the mockup), one stacked column below that; at 80x24 cut by priority (why, steps, then the rest) and show `…` where cut.
2. `internal/ui/detail.go`: `ardSaid(oi snapshot.OpenIssue) []string`. The snapshot holds no comment text (the snapshot package must not import `internal/github`), so build the quote from local close-out data: `Closeout.Reason` and `BlockReason.Text`, each passed through `Clean` (`internal/ui/sanitize.go`) and wrapped with `ansi.Wrap`, prefixed `┊ `. Every string from the snapshot (title, labels, reasons, cause) goes through `Clean`/`Trunc`. Add the footer line "Written by ard." only for this quote.
3. `internal/ui/model.go`: add to `Model` `detail bool`, `detailIssue int`, `back struct{view, selected int}`; add method `(m *Model) openDetail(n int)` (saves `m.view` and `m.selected` into `back`, sets `detail`) and `closeDetail()` (restores both). This is the single hook the other views call: views only need to resolve their selected issue number and call `openDetail`.
4. `internal/ui/keys.go` `handleKey`: after the help/confirm guards, if `m.detail`: `esc` calls `closeDetail`; `o` opens the issue URL (and `P`-free: only `o`, which opens the issue, then plan/PR when present via a second `o`-cycle is NOT used; use `o` for issue, and a `p`-less rule: `o` opens the PR if one exists, else the issue); `j`/`k` move to next/previous blocked issue; `1`-`5`, `tab` and `shift+tab` are ignored in detail so back-restore stays exact (or call `closeDetail` first, decide in code; the golden pins it). Outside detail: `enter` on a selected issue (`m.snap.Issues[m.selected].Issue` > 0) calls `openDetail`. Do not bind `R` or `U`.
5. `internal/ui/view.go`: in `Render`, branch `m.detail` before `renderBody` to `renderDetail`; `footer()` shows `esc back  j/k next blocked  o open  ? help  q quit` in detail and does not list `R`/`U`; add `enter  open issue` to `helpText`. Keep `fit` as the last step.
6. `internal/ui/detail_test.go` (new) and goldens under `internal/ui/testdata/` named `detail-<fixture>-80x24.golden` and `detail-<fixture>-160x45.golden` for fixtures needs-human, diff-guard-hold, review-failed, tests-failed, not-approved, checks-pending (built as `snapshot.Snapshot` literals with a fixed `TakenAt`, using the `-update` flag already in `ui_test.go`).

### Network inputs
None.

### Test plan
Command: `make lint test` (`go test ./internal/ui/...` for the loop).
- Golden `detail-<fixture>-{80x24,160x45}` for the six fixtures: state in the fixture, expected rows exactly width x height, file `internal/ui/detail_test.go`.
- `TestDetailEscRestores`: view 2, selected 3, `enter`, `esc`; expect `view==2`, `selected==3`, `detail==false`.
- `TestDetailEnterNoIssue`: empty snapshot, `enter`; expect no detail.
- `TestDetailSanitizes`: Block reason/Closeout reason containing `\x1b[31m`, `\x1b]0;x\x07`, bidi overrides, U+009B; rendered output has none of them.
- `TestDetailNoRerunKeys`: `R` and `U` do nothing; footer lacks them.
- `TestDetailOpen`: `o` calls the stubbed opener with an integer-built URL.
- Edge: issue not in `snap.Open` (snapshot refreshed and it closed): render "no longer open" and `esc` still works; nil costs show `-`; terminal below `minWidth`/`minHeight` shows "terminal too small".

### Risk
Low. UI only, read-only, no protected paths (`internal/ui` is not in merge.protected_paths), no migrations. Untrusted text is the one sensitive point and is covered by `Clean`. Views 1-4 (#670-#673) are in flight, so `enter` is wired in the shared body today and must merge cleanly with them; keep the hook to `openDetail`.

### Size
L (about 700 changed lines, mostly golden files). Files: `internal/ui/detail.go` (new), `internal/ui/detail_test.go` (new), `internal/ui/model.go`, `internal/ui/keys.go`, `internal/ui/view.go`, `internal/ui/testdata/detail-*.golden` (new, 12).
