# Plan for #722

## Implementation

### Steps
1. `internal/snapshot/issues.go`: add `Body string` (raw, untrusted; the UI cleans it) to `CachedIssue`. Check that the cache's merge/update code (`Add`, `cachedEntry`) copies the whole struct so Body survives.
2. `internal/snapshot/open.go`: add `Body string` to `OpenIssue` and set it in `deriveOpen` (`OpenIssue{..., Body: c.Body}`).
3. `internal/snapshot/blocking.go`: add `StartedAt time.Time` (the job's `CreatedAt`) and `Duration time.Duration` (`EndedAt - CreatedAt`, zero while the job runs) to `TimelineEntry`, filled in `Timeline`. Reason: the job table needs start time and duration, and the snapshot has neither today.
4. `internal/servecmd/snapshot.go`: in `cachingReader.SearchIssues`, set `Body: h.Body` on the `snapshot.CachedIssue`. `internal/ui` still does not import `internal/github` (`TestNoGitHubImport`).
5. `internal/ui/model.go`: new fields `detailScroll int` (description scroll offset) and `detailJob int` (selected job index, newest first). Reset both in `openDetail`, and when `detailIssue` changes.
6. `internal/ui/detail.go` (`renderDetail`): reshape the page.
   - Links panel: the issue URL (`IssueURL`) with `o` opens it. It is already there; keep the plan URL.
   - Labels panel: new helper `sortLabels` puts `ard:` labels (`labels.Prefix`) first, stable. Each label is passed through `Clean`.
   - New "Description" panel: `wrapText(oi.Body, inner, "")`, which already calls `Clean`. Apply `detailScroll` to the lines and show a `↑ n more / ↓ n more` marker. Show "no description" when empty.
   - Jobs panel: newest first (reverse `oi.Timeline`). Columns: `stage:role`, status, start (`15:04Z`), duration (`dur`), cost (`usd`). Mark the selected row with `▸` or `>` (ascii via `mdGlyphs`). Keep the lifetime and session line.
   - `pack` must give the description the spare rows; check how it behaves at 80x24.
7. `internal/ui/keys.go` (`m.detail` branch): `up`/`down` move `detailJob` (clamped). `pgup`/`pgdown` (and `ctrl+u`/`ctrl+d`) scroll the description. `enter` is inert for now (a stub comment pointing to part 3). `esc` already calls `closeDetail`, which restores the view and the selection; keep it. `o` already goes through the injected `m.open`, so the UI makes no direct process call. Update the help text in the detail header and in the help overlay (find it in `view.go`) with the new keys.
8. Golden files under `internal/ui/testdata/`, regenerated with `go test ./internal/ui -run <Detail> -update` and reviewed by eye.

### Network inputs
None.

### Test plan
Command: `make lint test`.
- `internal/ui/detail_test.go`:
  - `TestDetailBodyCleaned`: a body with `\x1b[31m` and OSC sequences must not reach the frame as ESC bytes.
  - `TestDetailLabelsCleaned`: a label with an escape sequence is cleaned.
  - `TestDetailLabelsArdFirst`: `bug`, `ard:pending`, `docs` gives `ard:pending` first.
  - `TestDetailJobsNewestFirstAndSelect`: with 3 jobs the newest is on top; `down` moves the marker; it clamps at both ends.
  - `TestDetailScrollBody`: a long body, `pgdown` moves the window; it clamps.
  - `TestDetailOpenURL`: `o` calls the fake opener with the issue URL; nothing happens when `open` is nil.
  - `TestDetailEnterInert` and `TestDetailEscReturns` (back to the view and selection the page was opened from).
  - Golden frames: a long body, many jobs (over 20), and 80x24 (plus 120x40 for the wide layout).
- `internal/snapshot` tests: `Body` is copied from the cache to `OpenIssue`; `Timeline` gives `StartedAt` and `Duration`, and zero duration for a running job.
- `internal/servecmd`: the `cachingReader` stores the body (extend the existing cache test).
- Edge cases: an empty body, no jobs, an issue that is no longer open, a very narrow terminal (18x8).

### Risk
Low to medium. It adds fields to the public snapshot types, which are used by golden tests and by the `ard serve` JSON if any. The change touches the untrusted-text path (it must go through `Clean`). No protected paths, migrations or concurrency changes. `Body` adds memory to the cache for bodies that can be large; consider truncating at about 16 KB in `cachingReader`.

### Size
L, about 400 to 700 changed lines including golden files. Files: `internal/snapshot/{issues,open,blocking}.go` and their tests, `internal/servecmd/snapshot.go` and its test, `internal/ui/{detail,keys,model,view}.go`, `internal/ui/detail_test.go`, `internal/ui/testdata/*.golden`.
