# Plan for #1253

## Implementation

### Steps

1. **New package `internal/statussummary`** (new; stdlib plus `internal/snapshot` types only, check `internal/archtest` layering rules before importing; if snapshot is not allowed, define a small input struct `Facts` here and map to it in servecmd). Files `summary.go`, `summary_test.go`.
   - Consts `Begin = "<!-- ard:summary:begin -->"`, `End = "<!-- ard:summary:end -->"`.
   - `Render(f Facts) string`: pure, deterministic Markdown including the markers. `Facts` holds: version, revision, host, serve start time; pause state (`Paused bool`, `Source` from a fixed vocabulary: `pause file`, `local paused`, `ard:pause label`, `paused on origin/main`, `low disk`, `budget`, `usage limit`); `Loops []LoopRow{Name, LastTick time.Time, Outcome, Next time.Time}` with outcome in `ok|error|skipped: paused`; `FailingScanners []ScannerRow{Name string, Streak int}` (name and count only, so issue #1254's richer failure detail can be added later without changing this block); `Jobs` as counts by stage plus `Used, Max` slots. Times print in UTC (RFC3339 minute precision) so the output is stable. Sanitise names with the same role-name regexp as `costblock` (`^[a-z0-9][a-z0-9-]{0,30}$`); drop others. No agent or issue text is ever a field.
   - `Splice(body, section string) string`: replace text between the first Begin and the following End; if absent, append `\n\n`+section at the end; text outside the markers is untouched (mirror `costblock.Splice/Cut`, `internal/costblock/costblock.go:349-361`). Cap the section size (about 4 KB) and keep the body under `costblock.MaxBodyRunes`.
2. **`internal/controller/status.go`**: no change to `statusBody` except none needed (the summary is appended on first update). Add nothing else; the create path stays as is.
3. **New `internal/servecmd/statussummary.go`**: `summaryLoop(w *wiring) controller.Loop` built like `digestLoop` (`internal/servecmd/digest.go`) and registered in `registerLoops` in `internal/servecmd/serve.go:~866` next to `digestLoop(w)`. It does not claim work (`Claims() == false`), runs on a 1m interval (add a default in the intervals table the same way the digest/costs loops do; check `internal/config` for the key list, and if a new `intervals.` key is needed that touches `.ard/config.yaml` or `internal/config/keys.go`, prefer reusing the existing fixed interval used by `budget`/`disk` loops to avoid a config change). Each tick:
   - read the status issue number from `w.statusIssue`; return if `<= 0` (not known, or a dry-run synthetic number: log `status.summary_skipped`);
   - build `Facts` from `w.snap.Take(ctx)` (`internal/snapshot/snapshot.go`: `Ticks []TickView`, `Pause []PauseView`/`Paused`, `Pool`, `Running []RunningJob`, `Scanners []ScannerView` where `Failing >= 1`) plus `w.Version`, build revision, `os.Hostname()`, and `w.Started`;
   - render; if equal to the last rendered section kept in memory, return (no GET, no write);
   - rate limit: if the last write was under 5 minutes ago (injectable clock, field `now func() time.Time`, as `digest.Deps.Now`), return and keep the change pending for the next tick;
   - take `w.bodyLocks.Lock(n)`, `Reader.GetIssue(ctx, n)`, `Splice` the body, and if the result equals the current body skip the write; else `w.Effects.UpdateIssueBody(ctx, n, next)`. Under `--dry-run` `effects.DryRun.UpdateIssueBody` (`internal/effects/dryrun.go:141`) records it in the ledger instead of editing. Record last-write time and last-rendered text only after success; a failed write is logged (`status.summary_failed`) and retried next tick.
   - The costs loop shares the body (cost table in the same issue) through `bodyLocks`, so re-read the body under the lock to avoid clobbering it or a hand edit outside the markers.
4. **Docs**, same PR: `docs/proposal.md` (Observability paragraph, line ~608: describe the summary block, markers, change-only and 5-minute rate limit, dry-run ledger, numbers and names only); `docs/site/operations.md` section "The status issue" (line 38-40: replace the claim with an accurate description and example rendering). Keep the markers wording consistent with the cost-table description.

### Network inputs
None.

### Test plan
Run `make lint test`.
- `internal/statussummary/summary_test.go`: `TestRender` golden (paused by each source, running, loops with ok/error/skipped, failing scanners, jobs by stage vs slots); `TestRenderDropsBadNames` (names with markdown or HTML are dropped); `TestSplice` (absent markers appends; present markers replace only the section; text before and after, including a hand edit, preserved; cost block untouched; idempotent when applied twice); `TestSpliceBrokenMarkers` (End before Begin or Begin only: append rather than corrupt).
- `internal/servecmd/statussummary_test.go` with the GitHub fake (`internal/github` fake, see `helpers` in other servecmd tests) and a fake clock: `TestSummaryCreate` (body without markers gets section appended); `TestSummaryUpdate` (changed facts after 5 min rewrite only the section, hand edit outside preserved); `TestSummaryNoopUnchanged` (no UpdateIssueBody call); `TestSummaryRateLimit` (change at +1 min makes no write, at +5 min writes once); `TestSummaryDryRun` (DryRun effects: ledger has one body-update entry, fake body unchanged); `TestSummarySkipsUnknownIssue` (number 0 or negative: no call); `TestSummaryWriteFailureRetries`.
- Edge cases: pause source precedence; loop that has not ticked yet (shows `—`); body near the size limit.

### Risk
Medium-low. No migration or public CLI change. Concurrency: the body is shared with the costs loop and the scanner pipeline, so the read-modify-write must run under `w.bodyLocks`. GitHub write volume is bounded to one edit per 5 minutes. Security: the block carries only numbers, loop, role, label and host names and times; no issue or agent text. A hostname is written to a possibly public issue, so the worker should confirm that is acceptable, since the issue asks for it. No protected paths (`.github/`, CLAUDE.md, etc.) are touched.

### Size
M to L (about 400 to 600 changed lines with tests and docs). Files: `internal/statussummary/summary.go` (new), `internal/statussummary/summary_test.go` (new), `internal/servecmd/statussummary.go` (new), `internal/servecmd/statussummary_test.go` (new), `internal/servecmd/serve.go`, `docs/proposal.md`, `docs/site/operations.md`.
