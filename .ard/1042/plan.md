# Plan for #1042

## Implementation

### Steps
1. `internal/redact/path.go`: widen `logNameRE` to `\.(?:log|jsonl)$`. Add new `CommitPaths(issue, hostLog) (logPath, jsonlPath string, err error)` that validates the `.log` name and returns the `.jsonl` sibling (same base, extension swapped). Keep `CommitPath` for existing callers. Add cases to `internal/redact/path_test.go`.
2. `internal/closeout/prepare.go` `prepareLog`: change to return both refs. Order: (a) `red.Log(ctx, j.LogPath, dst)` (redact, scan, cap) → `res.Clean` is staged as `<base>.jsonl`; flagged or error withholds both with one reason, as today. (b) New helper `renderLog(clean []byte, j Job, loc *time.Location) (string, error)`: split `clean` into lines, pick the Displayer by first line (`{"role"` is kimi, else claude, same rule as `agentLogSource.parse` in `internal/servecmd/agentlog.go`; move that choice into a small shared helper, e.g. new `agent.Detect` or a closeout copy if import rules forbid it; check the architecture test), build `[]transcript.Entry`, call `transcript.Build(entries, transcript.Options{Loc: loc})` then `transcript.Render(blocks)` (`internal/agent/transcript`; `Entry{Seq, Raw, Lines []agent.DisplayLine, At}`), prefix a new plain-text header (issue, stage/role, agent, model, job ID, start time with zone offset; fields from `Job` plus the zone). (c) `red.Text(ctx, rendered)`; error or `Flagged` withholds both files (fail closed). (d) Stage the rendered text as `<base>.log`. The `.log` is rendered only from `res.Clean`, never from the host log. `cleanTail` keeps working on the rendered `.log` for now (part 3 changes the comment tail); check `lastLines` still behaves.
3. `internal/closeout/prepare.go` extra worker-step logs (~line 211): handle the new two-ref return; `taken` de-dup keyed on both paths; a withheld extra log still sets `logWithheld` and the combined reason.
4. Display zone for close-out: reuse the `ARD_TIMEZONE` then `display.timezone` resolution in `internal/timefmt/timefmt.go` (the zone `servecmd/serve.go` uses). Pass the `*time.Location` into closeout through an existing options struct (new field, UTC when unset). `timefmt.Resolve(env, cfg, local)` returns a `timefmt.Zone`; transcript wants a `*time.Location`, so add a small accessor or pass the zone name and `time.LoadLocation` it. Wire it where closeout is built (find the constructor in `internal/closeout/closeout.go` and its caller).
5. `internal/servecmd/jobinfo.go`: `committedPathRE` logs alternative becomes `logs/[a-z0-9][A-Za-z0-9.-]*\.(?:log|jsonl)`. `findLog` keeps picking the `.log`; the `.jsonl` is a different suffix so the `HasSuffix(".log")` filter stays. Add the `.jsonl` sibling to the job's file list (new `ui.JobFile` label `"raw log"`, checked present via the same tree listing) so `File` can read it.
6. `internal/servecmd/agentlog.go`: `CommittedLog` prefers the `raw log` file when present; otherwise reads the `.log` and, if its first non-blank line starts with `{`, treats it as the raw stream (old jobs); otherwise (a rendered `.log` with no `.jsonl`) returns it as plain text with no entries, or `ok=false` with a note. `agentLogSource.parse` is unchanged. No backfill.
7. Kube: `internal/executor/kube/logs.go` only writes `h.LogPath` (`followLogs`); close-out takes `Job.LogPath` from the handle, so it uses the same path. Add a test or comment confirming this; no code change expected.
8. Docs: `docs/proposal.md` line ~114-116 (layout tree: add `.jsonl`) and the "All agent output is committed too" paragraph (~line 181): two files, 1 MiB cap on the `.jsonl`, `.log` rendered from it, scanned twice and withheld together; line ~593 (Log tab, committed source is the `.jsonl`); remove any "stream-json carries no time" note if present (grep found none in proposal.md, so likely already gone). Also `docs/site/command-center.md`, `docs/site/operations.md`, `docs/site/troubleshooting.md` wherever they describe committed logs (grep `\.log`). Check `docs/layout.md` needs no change.

Note: `internal/closeout/commitpaths_test.go` (`stageCallers`) requires every function that calls `stageFile` to call `red.Log` or `red.Text`; keep the redactor calls in the same function that stages each file (or update that test deliberately).

### Network inputs
None.

### Test plan
Command: `make lint test`.
- `internal/closeout/prepare_test.go`: `TestPrepareLogWritesBothFiles` (table: claude and kimi fixtures; expect `.jsonl` equal to the redacted stream and `.log` readable with header and `[HH:MM:SS]`).
- `TestPrepareLogSecretAfterUnescape`: a secret split by `\u` escapes or `\n` that the first scan misses but the second scan catches; expect both files withheld and one "log withheld" reason.
- `TestPrepareLogFirstScanFlags`: both withheld; redactor error: both withheld.
- `TestPrepareLogCap`: stream over 1 MiB; `.jsonl` is capped and `.log` ends on a whole block (no cut line).
- Unparsed line passes through verbatim; empty log; extra worker log with a withheld second file.
- `internal/redact/path_test.go`: `.jsonl` accepted, `.txt`, `..`, uppercase rejected.
- `internal/servecmd/jobinfo_test.go`: `committedPathRE` accepts `.jsonl`; `findLog` still ignores `.jsonl` and ties.
- `internal/servecmd/agentlog_test.go`: finished job with `.jsonl` sibling gives transcript, parsed and raw entries; old JSONL-only `.log` still renders; running job still reads `.tail` unfiltered.
- Kube: existing `internal/executor/kube` log tests pass unchanged.

### Risk
Medium-high. It is the committed-log secret path (invariant 7): the `.log` must come only from the cleaned, capped `.jsonl` bytes and one flagged file must withhold both. The viewer's path regex is also security-sensitive (it limits what `File` reads). No protected path in `merge.protected_paths` is edited (only `.github/`, CODEOWNERS, CLAUDE.md and similar are listed; docs and Go files are not). No migrations. Overlap with #1044 (`internal/redact`) and #1049 (`docs/proposal.md`, `internal/servecmd`) may conflict.

### Size
L. Files: `internal/redact/path.go` (+test), `internal/closeout/prepare.go` (+tests), `internal/closeout/closeout.go`, `internal/servecmd/jobinfo.go`, `internal/servecmd/agentlog.go` (+tests), `internal/ui` job file label if needed, `docs/proposal.md`, `docs/site/command-center.md`, `docs/site/operations.md`, `docs/site/troubleshooting.md`.
