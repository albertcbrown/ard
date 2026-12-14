# Plan for #1041

## Implementation

### Steps

1. `internal/agent/display.go`: `DisplayLine.Time` already exists; fix its comment (Claude events carry `timestamp`/`written_at`; Kimi lines inherit the last known time). Add optional footer fields on `KindDone` lines (new): `Status string`, `Turns int`, `DurationMS int64`, `InputTokens`, `OutputTokens`, `CacheTokens int`, `CostUSD float64`, `Result string`. Keep `Text` (the UI footer) unchanged.
2. `internal/agent/claude/display.go`: add `Timestamp`/`WrittenAt string` (RFC 3339, parsed with `time.Parse(time.RFC3339Nano, …)`; `timestamp` first, else `written_at`) and `message.usage` input/cache fields plus `subtype` to `displayEvent`. Set `Time` on every returned line (`system` api_retry, `result`, assistant/user blocks). Fill the new done fields from the `result` event (`usage` input_tokens, output_tokens, cache_read_input_tokens + cache_creation_input_tokens). An event with no time gives a zero `Time`. `PlainOrMalformed` lines stay zero-time. Add a new unexported `rate_limit_event` handling only if it already yields a line today (it does not; leave it out of the output).
3. `internal/agent/kimi/display.go`: Kimi events carry no time. The `Adapter` is stateless and `Display` is pure, so the "last known time" lives in the renderer (step 5): a zero `Time` inherits the previous block's time. Add a doc comment saying so. If a Kimi line ever carries `timestamp`, parse it the same way (optional, small).
4. New `internal/agent/transcript/` (new package, imports only `internal/agent`, `strings`, `time`, `fmt`; no UI, lipgloss or ansi). API (new):
   - `type Options struct { Loc *time.Location; ResultLines int /*default 20*/; ToolLines int /*default 5*/ }`
   - `type Block struct { Kind agent.LineKind; Time time.Time; Stamp string /*"[HH:MM:SS]" or ""*/; Head string; Lines []string; More int; Err bool; Seq uint64 }`, where `Seq` is a caller-supplied tag carried through.
   - `type Entry struct { Seq uint64; Raw string; Lines []agent.DisplayLine }`
   - `func Build(entries []Entry, o Options) []Block`: the grouping moved from `internal/ui/transcript.go` (`transcriptLinesF`): consecutive thinking merged into one `✻ thinking (N tokens)`; a tool call block with Input head lines (`HeadLines`) and `Detail`; a result under `⎿` with `agent.ResultPreview(body, o.ResultLines)` and `… +N lines`; the result straight after a Detail-bearing tool call is skipped; errors flagged `Err`; `done` footer; plain/malformed lines after the done line get a `── controller output ──` header block; malformed lines are passed through verbatim (`?` marker). Zero `Time` inherits the last known one.
   - `func Render(blocks []Block) string`: the plain text (no ANSI), `[HH:MM:SS] ` prefix per block via `o.Loc` (nil means UTC), footer from the new done fields (status, turns, duration, in/out/cache tokens, cost, result text). Left out: uuid, session id, system noise, init lists, usage objects, rate_limit_event. It must not filter or redact anything.
   - `func Header(...)` is NOT in this part (part 2).
5. `internal/ui/transcript.go`: replace the grouping in `transcriptLinesF` with a call to `transcript.Build`, then style each block (dimStyle, errorStyle, `highlightLine`, `ansi.Wrap`, ASCII glyph swap, seq per line) and prefix the `[HH:MM:SS]` stamp from `timefmt.Current().ShortSec`. Keep `transcriptLines` and `transcriptLinesF` signatures, the events interleave (`flushEvents`) and the trimmed marker in the UI. Update `AgentLine`/`AgentEntry` in `internal/ui/logtab.go` with `Time time.Time` and the footer fields, and copy them in `internal/servecmd/agentlog.go:105` and in `fixtureEntries` (`internal/ui/transcript_test.go`). For running-job tail entries the existing `logEntry.At` stays the fallback when `Time` is zero. The transcript stays unfiltered for running jobs.
6. Fixtures: add timestamps to `internal/agent/claude/testdata/synthetic_transcript.jsonl` (and the UI goldens `internal/ui/testdata/transcript-80.golden`, `transcript-120.golden`, regenerated with the `-update` flag; the diff must be timestamps only). Add new fixtures for the renderer under `internal/agent/transcript/testdata/`: `claude.jsonl`, `kimi.jsonl` (reuse `kimi/testdata/synthetic_transcript.jsonl` content) covering a tool error, a result over 20 lines (truncation marker), thinking, controller plain text, an unparsed line and the result footer.
7. Docs: `docs/proposal.md`, log viewing section (the Log tab paragraph near line 593): replace "Stream-json lines carry no time, so a line is stamped with the refresh in which the UI first saw it" with the fact that Claude events carry `timestamp`/`written_at` and Kimi lines inherit the last known time (the refresh stamp stays only as the fallback); mention the shared renderer. `docs/layout.md`: add a line for `internal/agent/transcript/` after the `internal/agent/kimi/` line (about line 24). Run the docs check (`internal/docscheck`) through `make test`.

### Network inputs
None.

### Test plan
Command: `make lint test` (or `go test ./internal/agent/... ./internal/ui/... ./internal/servecmd/...` while iterating).
- `internal/agent/transcript/transcript_test.go`: `TestRenderGolden` (table: claude, kimi) comparing `testdata/<agent>.golden` (update flag like the UI's `*update`), each covering tool error, truncation marker `… +N lines` (result of 25 lines, limit 20), thinking, controller plain text, unparsed line (verbatim), footer.
- `TestTimestampZone`: a `2026-01-01T23:30:00Z` event with `Loc` = `America/New_York` gives `[18:30:00]`; nil Loc gives UTC.
- `TestKimiInheritsTime`: Kimi lines with zero time inherit the previous block's time; before any known time, no stamp.
- `TestResultLinesOption`: `ResultLines: 3` cuts to 3 + `… +N lines`; default is 20.
- `TestNoFilter`: a text containing a token-shaped string is rendered as is.
- `internal/agent/claude/display_test.go`: `Time` parsed from `timestamp`, from `written_at`, zero when absent or malformed; done fields filled. `internal/agent/kimi/display_test.go`: Time stays zero.
- `internal/ui/transcript_test.go`: existing tests pass; goldens differ only by the added `[HH:MM:SS]` stamps; line width limits still hold.
- Edge: empty entries, only plain lines, a done line with missing usage.

### Risk
Medium. Pure refactor of a UI path with golden coverage; `agent.DisplayLine`/`ui.AgentLine` are shared interfaces consumed by `internal/servecmd`; no protected paths (`.github/` only), no migrations, no security code or concurrency. Invariant 7 is untouched because nothing here writes committed files (part 2). The renderer must stay filter-free.

### Size
L. Files: `internal/agent/display.go`, `internal/agent/claude/display.go` (+ test), `internal/agent/kimi/display.go` (+ test), new `internal/agent/transcript/*.go` and testdata, `internal/ui/transcript.go`, `internal/ui/logtab.go`, `internal/ui/transcript_test.go`, `internal/ui/testdata/transcript-*.golden`, `internal/servecmd/agentlog.go`, `internal/agent/claude/testdata/synthetic_transcript.jsonl`, `docs/proposal.md`, `docs/layout.md`.
