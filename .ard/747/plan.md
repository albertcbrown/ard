# Plan for #747

## Implementation

### Steps

Facts found: #733 (PR 748) is merged. The tail mechanism lives in `internal/scanner/logtail.go` (`TailSuffix`, unexported `writeTail`, `startTail`) and is used only by scanners (`internal/scanner/engine_job.go:118`). The UI source side is `scannerInfoSource.RunLog` in `internal/servecmd/scannerinfo.go:191`, which reads only `<log>.tail` while running. Agent jobs (worker, triage, reviewer) wait through `agentjob.Wait` (`internal/agentjob/job.go:42`) and have no tail. Marker files `.redacted`/`.unredacted` exist only for scanner logs; agent job logs are redacted at commit (internal/closeout), so a finished agent log is shown from the committed copy via `JobSource.File` (`internal/servecmd/jobinfo.go:201`, `findLog` at `:147`).

1. **New package `internal/logtail`** (new `logtail.go`, plus `logtail_test.go`): move `TailSuffix`, `writeTail` and `startTail` from `internal/scanner/logtail.go`, exported as `const Suffix = ".tail"`, `func Write(src string) error`, `func Start(ctx context.Context, src string, every time.Duration) (stop func())`. Keep the 64 KiB cap, 0600 mode, temp+rename, and removal on stop. Reason: scanners and agent jobs must share one mechanism, and `agentjob` must not import `scanner`. Check `internal/effects/archtest/arch_test.go` for import rules and add the new package if it lists packages.
2. **`internal/scanner/logtail.go`**: reduce to `const TailSuffix = logtail.Suffix` and thin wrappers calling `logtail.Write/Start` so `engine_job.go` and existing tests keep passing. Move the existing logtail tests to the new package; scanner tests stay green.
3. **`internal/agentjob/job.go`**: change `Wait` to start the tail on `h.LogPath` (when non-empty) with a default 2s interval and stop it (which deletes the file) before returning, via `defer`. Add an optional package var or extra field only if tests need a shorter interval; prefer a new `WaitOpts`-free approach: keep the signature, add `var TailEvery = 2 * time.Second`. Reason: all three agent runners (worker/run.go:436, triage/run.go:151, reviewer/run.go:207) get the tail without edits. The tail stops before close-out redaction runs.
4. **New `internal/agent/display.go`**: adapter-neutral display types and an optional interface.
   ```go
   type LineKind string // "thinking","text","tool","result","error","meta"
   type DisplayLine struct { Kind LineKind; Time time.Time; Text string /* full text, UI wraps */; Tool string; Arg string /* short one-line summary */ }
   type Displayer interface { Display(line []byte) []DisplayLine } // pure, one raw stream-json line; malformed line returns one Kind "error"-free "meta" line "unparsed line"
   ```
   Stream-json lines carry no time; `Time` is zero and the UI stamps lines by the tail file's mtime/arrival order (see step 8).
5. **`internal/agent/claude/display.go`** (new): `func (*Adapter) Display(line []byte) []agent.DisplayLine`. Handle `assistant` messages with content blocks `thinking`, `text`, `tool_use` (Tool=name, Arg from `file_path`/`path`/`command`/`pattern` input, first line, cut to ~80), `user` messages with `tool_result` (size in lines/bytes or first line), `result` with `is_error`, and `system`/`api_retry` as error. Ignore `rate_limit_event`, `thinking_tokens`, `ui_invalidate`. Empty thinking text (as in `real_success.jsonl`) yields no line. Never panic on bad JSON.
6. **`internal/agent/kimi/display.go`** (new): same method for `{"role":"assistant","content":...}`, `tool_calls[].function.{name,arguments}` (arguments is a JSON string; decode for the arg summary), `{"role":"tool","content":...}` as result, and `meta` lines (drop `session.resume_hint`, `system.version`).
7. **Source interface in `internal/ui/logtab.go`** (new):
   ```go
   type AgentLogSource interface {
       // AgentLog returns the log of the issue's current or latest job.
       AgentLog(ctx context.Context, issue int) (AgentLogResult, error)
   }
   type AgentLogResult struct { JobID, Adapter, State, Content, Note string } // State reuses LogRunning, LogRedacted, LogWithheld, LogExpired, LogNone
   func (m Model) WithAgentLog(src AgentLogSource) Model
   ```
   The UI never gets a path. In the same file: model state `logRaw bool`, `logFollow bool` (default true), `logScroll int`, a loaded-message type, a tick that reloads only while the snapshot shows the issue's latest job running (reuse the pattern at `scannerpage.go:184`), and a `mergeLog(events, lines)` function that interleaves controller events (`●`) and agent lines (`▸`/`◂`) ordered by time, stable so same-time items keep source order. Agent lines without time inherit the load time of the batch they first appeared in; keep them in order and in a ring capped at 256 KiB / 2000 lines, with an "earlier output trimmed" line at the top when trimmed. Wrap `thinking`/`text` with the existing `wrapped` helper (`masterdetail.go:353`); `tool` and `result` stay one line via `Trunc`. Run all text through `Clean`/`sanitize.go`. Raw mode shows each raw line cut with `Trunc`. When the state is not `running`, drop any raw content held and show only the filtered result, or "withheld" / "expired" / "no log".
8. **`internal/ui/masterdetail.go`**: replace the `case "Log":` body (`:460-469`) with a call to the log tab renderer; show a `following` / `paused` marker and `raw`/`parsed` marker in the tab header. Keep the old events-only output when no `AgentLogSource` is set. Window the lines to the pane height with a scroll offset.
9. **`internal/ui/keys.go`** (and where the Log tab handles keys): while the Log tab is active in view 3, `v` toggles raw/parsed, `j/k`/PgUp/PgDn scroll and set paused on scroll-up, `G`/End resume follow. Do not break the existing `j/k` list-move when another tab is active (check how keys.go routes `j/k` today and use focus on the detail pane, or add `ctrl`-free alternatives only if `j/k` conflicts; if it does, record the choice in the PR). Update the `hints` function (`masterdetail.go:510`) footer and the help text (`m.help` view in `view.go`) to list `v raw/parsed`, `G follow`, PgUp/PgDn.
10. **`internal/servecmd/agentlog.go`** (new) `agentLogSource` implementing `ui.AgentLogSource`, wired in `internal/servecmd/ui.go:36` (`.WithAgentLog(...)`, include it in `uiSources`). Resolve the issue's latest job from the store (the timeline's most recent `job` for the issue). Select the adapter by the job's role config for `Display`. Running: read only `<h.LogPath>+logtail.Suffix` using the existing `readLogFile` (1 MiB cap); never open `h.LogPath`. Finished: call `jobInfoSource.File` for the committed log; not committed yet → `withheld`; gone → `expired`; no handle → `none`. Never read `h.LogPath` of a finished agent job. The parse step (Display per line) runs in the source or UI via `agent.Displayer` from the registry, so the UI does not parse formats.
11. **Docs**: `docs/proposal.md`: update the view-3 Log tab description (parsed live timeline, follow/pause, raw toggle) and record that agent jobs follow the #733 rule (running = raw host-local `.tail`, deleted at job end, never committed; finished = filtered only). Check `docs/` for key listings (e.g. `docs/site/`) and update if the keys appear there. Proposal edits must keep `internal/docscheck` passing.

### Network inputs

None.

### Test plan

Command: `make lint test` (no network).
- `internal/agent/claude/display_test.go` `TestDisplay`: table from `testdata/real_success.jsonl` and a small synthetic file (new `testdata/synthetic_display.jsonl`) with thinking, text, tool_use, tool_result, error result and a malformed line. Expect kinds/summaries; malformed gives one meta line, no panic.
- `internal/agent/kimi/display_test.go`: same from `testdata/real_2.10.0_toolcall.jsonl` (Write tool call with arg `hello.txt`, result `Wrote 3 bytes…`, text `done`, resume hint dropped) and `synthetic_malformed.jsonl`, `synthetic_error.jsonl`.
- `internal/logtail/logtail_test.go`: moved tests (cap, partial first line dropped, 0600, stop removes file, idempotent stop).
- `internal/agentjob/job_test.go` `TestWaitWritesAndRemovesTail`: tail exists while running, gone after Wait returns, including on cancel.
- `internal/ui/logtab_test.go`: `TestMergeOrder` (events and agent lines interleave by time, ties stable); `TestFollowPause` (follow sticks to bottom on new lines, `k`/PgUp pauses, `G` resumes, markers shown); `TestRawToggle` (`v`); `TestTrim` (over cap shows "earlier output trimmed", newest kept); `TestWrap` (thinking wraps at pane width, tool line stays one line); `TestFinishedDropsRaw` (running then finished switches to filtered result, raw text gone from view); `TestWithheldExpired`.
- `internal/servecmd/agentlog_test.go`: `TestAgentLogNeverOpensRawLog` (running: temp dir with log containing a secret marker and a `.tail` with other text; the result holds only the tail text; make the raw log unreadable (mode 000) so any open would fail the test); finished uses committed copy; missing → withheld/expired.
- Goldens `view3-log-120x40.golden` and `view3-log-160x45.golden` in `internal/ui/testdata` using the existing golden helper (see `masterdetail_test.go`); regenerate with the repo's update flag, then review. Existing view-3 goldens and help goldens (`200x60-help.golden`) change for the new keys; review diffs.
- Failure cases: source error shows an inline error line; very long single line; empty tail.

### Risk

Medium. Security-sensitive: raw unredacted agent output is read by the UI from a host-local file (owner-approved, #747 comment). Mitigations: file is 0600, UI gets content not paths, test that the raw log is never opened, tail is deleted before close-out redaction and commit (invariant 7 unchanged). Concurrency: a goroutine in `agentjob.Wait` must stop before return. Public interfaces: new `agent.Displayer` (optional, adapters not breaking), `ui.AgentLogSource`. No migrations. No protected paths (`.github/`, `.ard/config.yaml`, `.ard/workers|triage|scanners|reviewers`) touched. Open point: possible `j/k` key conflict with list movement.

### Size

L. About 1,200 to 1,800 changed lines including goldens and tests. Files: `internal/logtail/{logtail.go,logtail_test.go}` (new), `internal/scanner/logtail.go` and its test, `internal/agentjob/job.go` and test, `internal/agent/display.go`, `internal/agent/claude/display{,_test}.go`, `internal/agent/kimi/display{,_test}.go`, testdata, `internal/ui/logtab{,_test}.go`, `masterdetail.go`, `keys.go`, `view.go`, `model.go`, `internal/servecmd/agentlog{,_test}.go`, `ui.go`, `docs/proposal.md`, goldens. Large-change note: if it passes 2,000 lines, split goldens into the same PR but keep steps 1–3 as a first commit.
