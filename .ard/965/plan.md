# Plan for #965

## Implementation

Decision: no controller change. The viewer infers the controller section (the issue allows this): the first non-JSON line after the agent's final `result` event starts a "controller output" section. The header is `── controller output ──` (or `── tests: <cmd> ──` is left for a later marker). This keeps the change inside the UI and the displayers.

### Steps

1. `internal/agent/display.go`: extend `DisplayLine` (keep `Arg`, `Text`):
   - new `Body string` (KindResult/KindError: the full result text), new `Input string` (KindTool: the full command, pattern or path; for Edit/Write a new `Detail string` such as `Wrote 42 lines` or `+12 −3`), new `Tokens int` (KindThinking, 0 if unknown), new `Final *FinalInfo` not needed: add kinds `KindDone` (footer: Text `Done in 4m 12s · 38 turns · $1.23`), `KindPlain` (non-JSON text line, Text is the line), `KindMalformed` (JSON-looking line that failed to parse, Text is the line). Add `KindSystem` for hidden-by-default events (init, ui_invalidate, thinking_tokens) so raw/parsed can still choose to show them.
   - Update the `Displayer` doc: a non-JSON line gives KindPlain with its text; a line starting with `{` that does not parse gives KindMalformed with its text; never "unparsed line".
   - New helpers `ResultPreview(body string, max int) (lines []string, more int)` and `HeadLines(s string, n int)`.
2. `internal/agent/claude/display.go`: 
   - Non-JSON line: `KindPlain` (trimmed right, text kept); `{…` that fails Unmarshal or has no type: `KindMalformed`.
   - `tool_use`: set `Tool`, `Arg` (unchanged), `Input` = full value of the same key list as `toolArg`; for Edit/Write/MultiEdit compute `Detail` from `content` (line count: `Wrote N lines`) or `old_string`/`new_string` (`+A −B`).
   - `tool_result`: add `Body: resultText(...)` besides the summarized `Text`. Detect non-zero exit text only via `is_error` (no guessing).
   - `thinking`: keep emitting KindThinking, `Text` stays (UI never shows it in transcript); set `Tokens` when the event has `usage` output tokens, else 0.
   - `result` event: not-error → `KindDone` with `duration_ms`, `num_turns`, `total_cost_usd` (add these fields to `displayEvent`); error stays KindError. `system` init and other ignored events → none (as today); the parsed view keeps hiding them.
3. `internal/agent/kimi/display.go`: same mapping (non-JSON → KindPlain/KindMalformed, `Body` on tool results, `Input` on tool calls from `arguments`); no Done event.
4. `internal/ui/logtab.go`: extend `AgentLine` with `Body, Input, Detail string` and `Tokens int`; thread through `internal/servecmd/agentlog.go:105`. Add a transcript renderer `transcriptLines(entries []logEntry, trimmed bool, w int, ascii bool) ([]string, []uint64)` (new file `internal/ui/transcript.go`) producing:
   - text: `● ` + word-wrapped full text (`ansi.Wrap`, hanging indent of 2), blank line between turns;
   - tool: `● Name(input)` wrapped/indented, first 5 lines then `… +N lines`; Edit/Write get `⎿ Detail`;
   - result: indented `⎿` + first 4 lines then `… +N lines`; `errorStyle` when KindError;
   - thinking: one dim `✻ Thinking…` (`(N tokens)` if known), consecutive thinking collapsed;
   - Done: dim `✻ Done in …`; skip system/meta;
   - KindPlain after a Done line (or the final result): once, a header `── controller output ──`, then lines dim, wrapped; KindPlain before any Done is shown dim without header; KindMalformed shown as `? text`;
   - ASCII fallback glyphs (`*`, `|_`, `...`) when `m.ascii`; use `Clean` on all text; every line carries its entry seq.
   Replace `logRaw bool` with a `logMode` (transcript=0 default, parsed, raw) in `internal/ui/model.go:131` and a `jobLogMode`; the `raw_log` key (`logKeyPress` line ~405) cycles transcript → parsed → raw. Update `mergeLog` so plain/malformed lines show their text in parsed view (`meta`→ label `output`/`?`), and `KindDone` shows in parsed as `result`. Update cache keys (`logAllLines`, `jobLinesKey`) with the mode. In transcript mode the timeline's controller events are omitted from the Log tab? No: keep them: render them as dim `· msg attrs` rows interleaved by time, so the tab keeps its content.
5. `internal/ui/jobpage.go` (`jobLogBody`, `jobMaxW`, `jobLogMarker`) and `logtab.go` (`logTabLines`): select renderer by mode; marker names the mode (`live · transcript`, `· parsed`, `· raw`; finished log also names the mode). In transcript mode lines always wrap: `maxW` returns 0 and `wrapAct` scroll_left/right are no-ops; `w` still applies to raw. Update the help text at `internal/ui/help.go:26`, `internal/ui/masterdetail.go:531,652` and `internal/ui/view.go:153` (`raw/parsed` → `view`). Redaction and tail reads are untouched (`internal/servecmd/agentlog.go` still reads only `.tail` or the committed copy).
6. Fixture: new `internal/agent/claude/testdata/synthetic_transcript.jsonl` (hand-written, synthetic): init, thinking, assistant text, Bash heredoc tool_use (8 lines), ok result (10 lines), failing result with `is_error`, Edit and Write tool uses, final `result` event, then plain `go vet ./...` / `go: downloading …` lines and one malformed `{bad`. A kimi counterpart `internal/agent/kimi/testdata/synthetic_transcript.jsonl`.
7. `docs/proposal.md` (lines ~593 and ~596, job page and Log tab bullets): describe the transcript default, the transcript → parsed → raw cycle, the controller-output section and that raw/parsed remain. Keep edits to those two bullets to limit conflicts with #944, #952 and #971. Also check `docs/site/command-center/issue-and-job-pages.md` (new on main) and any other page that says `v raw`, and run the docs check (`internal/docscheck`) through `make test`.

### Network inputs

None.

### Test plan

Command: `make lint test` (single: `go test ./internal/agent/... ./internal/ui/... ./internal/servecmd/...`).
- `internal/agent/claude/display_test.go`: non-JSON line → KindPlain keeping text; `{not json` → KindMalformed with text; tool_use Bash heredoc keeps full `Input`; Edit/Write `Detail`; error result has `Body` and KindError; final result → KindDone footer text; thinking with and without tokens; system init → none. Update the existing synthetic_display expectations that said `unparsed line`.
- `internal/agent/kimi/display_test.go`: same for plain/malformed, `Body`, `Input`.
- `internal/ui/transcript_test.go` (new, table-driven): wrap at 80 and 120 columns; heredoc cut at 5 lines + `… +N lines`; result preview + `… +N lines`; error style; collapsed thinking; footer; controller header appears once after Done and before plain lines; plain lines with no Done; malformed `?`; ASCII mode; hidden system events.
- Goldens `internal/ui/testdata/transcript-80.golden` and `transcript-120.golden` from the fixture (follow the existing golden update flag in `internal/ui/ui_test.go`).
- `logtab_test.go`, `jobpage_log_test.go`, `keys_remap_test.go`: toggle cycles transcript → parsed → raw → transcript; marker names the mode; default is transcript; live append through `mergeTail` adds lines while following; a `w` key in transcript does not change wrapping; no `unparsed line` anywhere (grep test over the fixture output).
- `internal/servecmd/agentlog_test.go`: new fields pass through; a running job still reads only the `.tail` and a finished one only the committed copy.
- Edge: empty body result `(empty)`; CRLF; very long single token; wide runes; 2000-entry cap with trimming keeps seqs stable.

### Risk

Medium. Public `agent.DisplayLine` and `agent.Displayer` change (additive fields and kinds; kimi and claude both implement). UI key `raw_log` semantics change (two modes to three), affecting help text and remap tests. No migrations, no concurrency change. Redaction path is unchanged; the full result `Body` is only held in memory from the same sources as today. No protected paths (`.github/`, CODEOWNERS, CLAUDE.md) are touched; docs/proposal.md overlaps open issues #944, #952, #971 and jobpage.go with #944.

### Size

L. Files: internal/agent/display.go, internal/agent/claude/display.go, internal/agent/kimi/display.go, internal/servecmd/agentlog.go, internal/ui/{logtab.go,jobpage.go,model.go,masterdetail.go,view.go,transcript.go (new)}, tests and goldens, two fixtures, docs/proposal.md. Expect roughly 1,200 changed lines including goldens, under the worker's limit.
