# Plan for #901

## Implementation

### Steps
All code is in `internal/ui` (package `ui`) unless noted. Build current main (it already has part A: `snapshot.ClosedIssue`, `Snapshot.OutsideWindow`, `OpenIssue.Author/PR`, `JobSource.IssueJobs`, `Model.detailJobs/detailJobsFor/detailJobsErr`, and the key map `m.act(keymap.ScreenIssueDetail, …)`). Today the jobs table still reads `OpenIssue.Timeline` newest first and `detailJobs` is loaded but unused.

1. **`detail.go`: a job-row source (new `detailJobList(m Model) []IssueJob`).** Return `m.detailJobs` (oldest first) when `m.detailJobsFor == m.detailIssue` and loaded; otherwise convert `oi.Timeline` (snapshot, newest first) to `[]IssueJob`, reversed to oldest first, so the page works with no `JobSource` and before the load returns. Reason: one ordered list feeds the table, selection, and `openJob`. Do not sort in two places.
2. **`detail.go`: rewrite `jobRows`** to take `[]IssueJob`, `now time.Time`, and render oldest first (index k is row k, no `n-1-k`), with columns `#`, `started`, `stage:role`, `attempt`, `status`, `duration`, `cost`. `#` is the 1-based position. A running job (`Status` running, `End` zero) shows duration `dur(now.Sub(Start))` from `m.clock()` (live), cost `—`; others show `dur(Duration)` or `-`. All text through `Clean`/`Trunc`. Keep the `N jobs` footer line and the scroll window around the selection (start = clamp(sel-rows+1)). Update the `detailJob` comment in `model.go:61` to "oldest first".
3. **`detail.go`: selection on open.** Add `func defaultJobSel(jobs []IssueJob) int`: index of the running job (last one if several), else `len-1`. Set `m.detailJob = -1` (new sentinel, "not chosen yet") in `openDetail` and `nextBlocked`; when the list first becomes available (`onIssueJobsLoaded`, and in the render/`detailJobMove`/`openJob` through a small `m.jobSel()` helper) resolve -1 to `defaultJobSel`. Any `↑/↓` press fixes the value. `detailJobMove` clamps against `len(detailJobList(*m))` (not only `findOpen`).
4. **`jobpage.go:110` `openJob`:** use `detailJobList` and index directly: `id := jobs[m.jobSel()].JobID` (remove the `len-1-` flip, flipped together with the order in step 2). It must work for closed issues (no `findOpen`). Row restore: `jobKey` at `jobpage.go:161` already keeps `detailJob`; keep it, and make sure `closeDetail`/`onIssueJobsLoaded` do not reset it while the job page is open.
5. **`detail.go`: one layout (`renderDetail`).** Delete the closed-issue stub (`if oi == nil && queued == nil {…}`, lines ~256–280). Build a `detailFacts` value from either `oi` (open) or `snapshot.ClosedIssue` (closed cache), else from jobs only. Panels, same on both: Facts (new; link `IssueURL`, state, labels via `sortLabels`, `reporter` from `Author`, PR `#n` plus `PRURL` link when `PR>0` else `no PR`, totals), Description, Jobs, plus the existing Why/Do/Said panels for open issues only. State text: open / `~ WAITING` / `! BLOCKED` / queued-for-approval as today; closed shows `closed as completed` or `closed as not planned` (from `StateReason`, anything else `closed`) and `closed <remaining(now-ClosedAt)> ago`. Totals: use `snapshot.FinishedView` and `finishedFacts` (`stages.go:973`) when found, else compute from `detailJobs` (sum of known `CostUSD`, count by stage, first `Start` to `ClosedAt`). The `no longer open` text remains only when nothing is known and there are no jobs.
6. **Beyond the cache window** (`s.OutsideWindow(n)` true): show Jobs and totals from `detailJobs`, title from `detailTitle`/`Finished`, else `#n`, and the line `older than the closed-issue cache (7 days / 200 issues): description, labels and reporter are not kept`. No description panel. Header title never empty.
7. **`detail.go`: description keeps structure.** Replace `descAll`/`wrapText(oi.Body…)` use with new `renderBody(body string, w int) []string`: `Clean` the whole text, split on `\n`, keep blank lines, wrap each line to `w` with hanging indent for list items (`-`, `*`, `1.`), keep `#` headings as their own line (styled bold via existing style, text kept), plain text only, no links followed. `descAll` takes the body string so closed issues work; `detailScrollBy` uses the same. Cap total lines (e.g. 2000) to bound cost.
8. **Header and hint** (`renderDetail` `hint`, and the keymap footer if it comes from `keymap`): keep current keys; no new keys in this part (o/O/a/Related belong to #903 and later). Footer must still fit 80 columns.
9. **Goldens and tests** (below), then update `docs/proposal.md` line 576–579 neighbourhood: the "issue detail" bullet (find with `grep -n "issue drill-in\|Issue detail" docs/proposal.md`; the job-page bullet is at ~579). Say: one layout for open and closed issues, jobs oldest first with attempt and live duration, running job (else newest) selected on open, `esc` restores the row, description keeps line breaks/headings/lists, and the beyond-window note. Do not touch the job-page "UI never reads a raw log" wording (part C owns it).

### Network inputs
None.

### Test plan
Test command: `make lint test` (or `go test ./internal/ui/...` while iterating; `go test ./internal/ui -run Golden -update` to regenerate goldens, then review the diff by eye). No network.

Unit tests (`internal/ui/detail_page_test.go`, `jobpage_test.go`; update `TestDetailJobsNewestFirstAndSelect` to oldest first):
- `TestDetailJobsOldestFirst`: 3 jobs, rows read #1 oldest … #3 newest.
- `TestDetailSelectsRunningElseNewest`: with a running job in the middle, selection is that row; with none, the last row; sentinel resolves after `issueJobsLoadedMsg`.
- `TestOpenJobMapsRowToJobID`: select row 0 and row n-1; `openJob` loads the right `JobID` (guards the index flip), also for a closed issue.
- `TestJobPageEscRestoresRow`: select row 1, `enter`, `esc` (twice if in the file view); `detailJob` unchanged and the marker is on row 1.
- `TestRunningDurationLive`: running job with `Start = now-90s`, `Duration=0`; row shows `1m 30s` and cost `—`; advance the fake clock, duration grows.
- `TestRenderBodyKeepsStructure`: input with blank lines, `# Heading`, `- item`, `1. item`, control chars and an ANSI escape; output keeps line breaks and list markers, the escape is stripped; a long list item wraps with hanging indent.
- `TestDetailClosedStateReasons`: completed / not_planned / unknown reason text.
- Edge: zero jobs (`no jobs recorded`), `IssueJobs` error (held message from `detailJobsErr`), nil `JobSource` (falls back to `Timeline`), 100+ jobs scroll window, very long title.

Goldens (`testdata/detail-<case>-80x24.golden` and `-120x40.golden`, via a new `TestDetailLayoutGolden` using `checkFrame`): `open`, `waiting`, `blocked`, `running`, `closed-completed`, `closed-notplanned`, `closed-nopr`, `beyond-window`. 16 files. Existing detail goldens that show the jobs table will change (order, new columns); regenerate and review them.

### Risk
Medium. UI only: no migrations, no security-sensitive code beyond rendering untrusted text (every field must go through `Clean`; the body renderer must not skip it), no concurrency beyond the existing `tea.Cmd` load. The index flip in `openJob` is the likeliest bug, hence its own test. Many existing goldens change. Protected paths: none touched (`docs/proposal.md` and `internal/ui` are not in `merge.protected_paths`). Overlaps with open issues #902 (job page) and #903 (detail keys) in `jobpage.go` and `keys.go`; this plan avoids `keys.go`.

### Size
L (about 900–1,500 changed lines, most in goldens). Files: `internal/ui/detail.go`, `internal/ui/jobpage.go`, `internal/ui/model.go`, `internal/ui/detail_page_test.go`, `internal/ui/jobpage_test.go`, new golden test file `internal/ui/detail_layout_test.go`, `internal/ui/testdata/detail-*.golden`, `docs/proposal.md`. Under the 3,000-line block limit.
