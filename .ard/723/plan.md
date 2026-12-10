# Plan for #723

## Implementation

### Steps

1. `internal/servecmd/jobinfo.go` (new): define the provider the UI will use, with types declared in `internal/ui` (new `ui.JobSource`, see step 3) and implemented here by `jobInfoSource`. Backing:
   - `*state.Store`: `Job(ctx, id) (state.Job, error)` and `JobUsage(ctx, id) (state.JobUsage, error)` (both exist; `state.ErrNotFound` for a missing job). Fill facts: ID, Stage, Role, Status, Attempt, CreatedAt/EndedAt (start and end), duration, `CostUSD` (job `CostUSD` falling back to `JobUsage.CostUSD`), `JobUsage.Tokens` (Input/Output/CacheWrite/CacheRead), `FailReason`, `Branch`, `PR`.
   - Files from the controller's bare clone at `clonePath(home, repo)` (`internal/servecmd/clone.go`), read at the revision `seedRef` (`refs/ard/seed/main`; confirm during work whether a fresher ref than the startup seed exists, e.g. what the committer/janitor fetch; if none, document that files appear after the clone's next fetch) through `gitx.Git.ListTree(ctx, dir, rev, ".ard/<n>/logs/")` and `FileAt(ctx, dir, rev, path, maxBytes)` (both exist and are read-only, controller-owned repo only). Never read a host log under `~/.ard/work` and never import or call `internal/redact` from this code.
   - Output file list for a job (all optional; each entry has Label, Path, Exists): close-out `.ard/<n>/<stage>-<role>.md`; log: among `.ard/<n>/logs/` names that start `<stage>-<role>-` and end `.log` (format from `redact.CommitPath` / `workspace/layout.go:51`, `20060102T150405.000Z`), choose the one whose embedded timestamp matches the job (check which timestamp layout.go's caller passes, expected job start/CreatedAt; pick the nearest within a small window and fail to "none" if ambiguous); costs record `.ard/<n>/costs/<jobid>.json` (path from `closeout.usagePath` shape; build the string locally, it is unexported). A log path is only ever the committed `.ard/<n>/logs/...` path, validated with a regexp before reading.
   - Cap content reads at 1 MiB (`maxBytes`; invariant 7 caps committed logs at 1 MiB). Return errors wrapped with context, not swallowed; the UI shows them via `Clean`.
2. `internal/servecmd/serve.go` / `internal/servecmd/ui.go`: construct the source where the other UI callbacks are built (see `runWithUI` args) and pass it through a new `ui.Model.WithJobs(src)` builder, the same pattern as `WithHold`/`WithRunNow`. When state or clone is missing, pass nil and the page shows "job details unavailable". Keep `runWithUI`'s signature change minimal (add one parameter or a small options struct) and update callers in `uiserve_test.go`.
3. `internal/ui/jobpage.go` (new): types and interface (the `ui` package must not touch the state DB or file system):
   ```go
   type JobFacts struct { ID, Stage, Role, Status string; Attempt int; Start, End time.Time; Duration time.Duration; CostUSD *float64; Tokens *JobTokens; FailReason, Branch string; PR int }
   type JobFile struct { Label, Path string; Present bool; Note string }
   type JobSource interface {
       Job(ctx context.Context, id string) (JobFacts, []JobFile, error)
       File(ctx context.Context, jobID, path string) (content string, ok bool, err error)
   }
   ```
   `File` must only accept paths it listed for that job. Add model fields in `internal/ui/model.go`: `jobs JobSource`, `jobPage bool`, `jobID string`, `jobFile int`, `jobView bool` (file view open), `jobScroll int`, plus cached results loaded through a `tea.Cmd` returning new messages `jobLoadedMsg`/`fileLoadedMsg` (the source may block on git/SQL, so never call it in `View`).
4. `internal/ui/jobpage.go`: `renderJobPage(m Model, bodyH int) []string` in the style of `renderDetail` (`internal/ui/detail.go`) with `panel`/`pack`: header line "ard › repo › #n › job <stage>:<role>" plus hint; panels "Job" (ID, stage:role, status, attempt, start/end UTC `15:04:05Z`, duration via `dur`, cost via `usd`, tokens, fail reason, branch/PR with `IssueURL`-style link text), "Output files" (list with `selStyle`-like marker `g.ptr`, missing ones dimmed "not committed yet"). Every string from the source goes through `Clean`/`Trunc`/`wrapText`. File view: `renderJobFile` shows the title with the file label, scrollable lines (`wrapText` of `Clean`ed content; use `Clean` per line so newlines are kept as line breaks by splitting first), with `↑ n more / ↓ n more` marker like `descLines`. For the log with no committed copy the file row reads and the view shows exactly `no redacted copy yet`. Footer/hints in `internal/ui/view.go` `footer()`: job page "esc back  ↑/↓ file  enter view  ? help  q quit"; file view "esc back  ↑/↓ pgup/pgdn scroll  q quit". Add the branch to `Render` in `view.go` (near `case m.detail:`, ~line 224) before the detail case; also update `renderHelp` lines (~281-283).
5. `internal/ui/keys.go`: in the `m.detail` block replace the inert `case "enter"` with opening the job page for the selected job (`oi.Timeline` index `len-1-m.detailJob`, newest first, as `jobRows` does; ignore when no jobs or no source). Add a `m.jobPage` branch before `m.detail` handling: `esc` closes the file view first, then the page; on close, `m.detailJob` is left untouched so the same job stays selected (do not reset it; `openDetail` resets only on a fresh open). `up/down`/`j/k` move the file selection, `enter` opens the file, `pgup/pgdn/ctrl+u/ctrl+d` scroll the file view, `?` and `q` as elsewhere; `h`/`H`/`o` inert.
6. `docs/proposal.md`: update the command-center paragraph(s) (search "command center" / `ard serve` terminal UI) to describe the job page, the committed-redacted-log-only rule (path `.ard/<n>/logs/`, "no redacted copy yet") and the keys. Update any key help list in `README`/`docs/site` that lists detail-page keys (grep `pgup/pgdn text`); run `make lint test` to see the docs check (`internal/docscheck`).
7. Tests and golden frames per the test plan (below), then run `make lint test`.

### Network inputs

None.

### Test plan

Run `make lint test`. Goldens regenerate with the existing `-update` flag in `internal/ui` (see `detail_page_test.go`).

- `internal/ui/jobpage_test.go`:
  - `TestJobPageFacts`: fake `JobSource`, all facts shown; failed job shows fail reason; PR job shows PR; nil cost shows `-`.
  - `TestJobPageEnterEsc`: from the issue detail with the third job selected, `enter` opens the page, `esc` (file view, then page) returns with `detailJob` unchanged and the same row marked.
  - `TestJobPageNoSource` / enter with no jobs: inert, no panic.
  - `TestJobFileUntrusted`: file content and facts containing ESC/CSI/OSC sequences, bidi overrides, C1 controls, `\r`, tabs, and very long lines never reach the frame (`ansi.Strip` equals frame; no `\x1b` besides the renderer's own style).
  - `TestJobLogNoRedactedCopy`: log entry not present shows `no redacted copy yet` in the list and file view.
  - `TestJobFileScroll`: pgdn/pgup clamp; content shorter than the screen.
  - Small terminals (`80x24`, `minWidth`/`minHeight`) pass `checkFrame`.
  - Golden frames: `job-page-120x40`, `job-page-80x24`, `job-file-120x40`, `job-nolog-120x40` ("no redacted copy yet" state), `job-nolog-80x24`.
- `internal/servecmd/jobinfo_test.go` (real `state.Store` in a temp dir and a temp bare git clone using the existing `gittest` helpers as `clone_test.go` does):
  - `TestJobInfoFacts`: job plus `RecordStepUsage` gives cost and tokens.
  - `TestJobInfoFiles`: committed close-out, log and costs file are listed; a missing log gives Present=false.
  - `TestJobInfoRedaction` (the planted-token test): write a raw log containing a planted token under a fake host log dir (`~/.ard/work/...` layout) and commit only a redacted copy; assert the source never returns the token and never opens the host path (the source is constructed without any host log directory). Also a UI-level test with a fake source whose `File` rejects anything not under `.ard/<n>/logs/`, and an end-to-end frame check that the planted token is absent.
  - `TestJobInfoFilePathRejected`: `File` with `../`, an absolute path, another job's path or a host path returns an error.
  - Oversize blob (over 1 MiB) is an error shown as a note, not a crash; unknown job gives a not-found error shown in the page.
  - Two logs for the same stage and role (attempts) pick the right one.

### Risk

Medium. Invariant 7 (redacted logs) is the main concern: the code must read only committed blobs from the controller clone and never the host log or the redactor; tests above guard it. No protected paths from `merge.protected_paths` are touched (`internal/` and `docs/proposal.md` only). No migration, no public CLI change, no concurrency beyond a `tea.Cmd` reading SQLite and git. Uncertain point: which clone ref holds the latest committed logs (the seed ref may be stale) and how the log file's timestamp maps to a job; the worker should settle both by reading `internal/executor/workspace/layout.go` callers and the committer fetch path, and note the result in the PR.

### Size

L (about 700 to 1,000 changed lines including goldens). Files: `internal/servecmd/jobinfo.go` (new), `internal/servecmd/jobinfo_test.go` (new), `internal/servecmd/ui.go`, `internal/servecmd/serve.go`, `internal/servecmd/uiserve_test.go`, `internal/ui/jobpage.go` (new), `internal/ui/jobpage_test.go` (new), `internal/ui/model.go`, `internal/ui/keys.go`, `internal/ui/view.go`, `internal/ui/testdata/job-*.golden` (new), `docs/proposal.md`, possibly `docs/site`.
