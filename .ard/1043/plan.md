# Plan for #1043

## Implementation

### Steps
1. `internal/closeout/prepare.go`: split `renderLog` so the block list is reachable. New `buildBlocks(clean []byte, loc *time.Location) (name string, blocks []transcript.Block)` holds the entry/Displayer/`transcript.Build` part (agent choice by the `{"role"` sniff stays); `renderLog(clean, j, loc)` calls it and keeps the header and `transcript.Render` as today. No behaviour change; the build passes.
2. `internal/closeout/prepare.go`: replace `cleanTail`, `lastLines` and the consts `tailLines`, `tailLineRune` with new `tailText(blocks []transcript.Block) string` and `const tailLines = 30`. Walk blocks from the end and group a nested result/detail (`Block.Nested`) with the tool block above it. Add whole groups while the rendered line count (`strings.Count(transcript.Render(group), "\n")`) stays within 30; always take at least the last group. If that single group exceeds 30 lines, keep its last 30 lines with a leading `…` line (the only mid-block cut). Keep the `tailMaxBytes` (8 KiB) cap, dropping whole groups first, then cutting the oversized single group by bytes with `strings.ToValidUTF8`. Drop leading blank gap lines.
3. `internal/closeout/prepare.go`, `prepareLog`: call `buildBlocks` once, render, scan the rendered text (existing `red.Text`), then build the tail from the same blocks and scan the excerpt again with `red.Text`, failing closed (error or `Flagged` gives `""`, which `prepare.go:324` already turns into `TailWithheld`). New small func `cleanTail(ctx, red, blocks)` keeps that name and does tail + scan. Unparsed lines come through as `KindMalformed` blocks, so they stay in the tail verbatim. A legacy JSONL-only log needs no extra path: `prepareLog` always renders from the clean raw bytes using part 1's renderer.
4. `internal/closeout/comment.go` (~line 120): change the heading `"Last 50 log lines:\n"` to `"Last log lines:\n"`. Keep `sanitize` and `fenceFor`. The "Output: log" link already points at the `.log`; leave it.
5. Goldens/tests (see Test plan); update `internal/closeout/testdata/comments/failed_tail.golden` and `usage_limit.golden` for the new heading (run `go test ./internal/closeout -update`, then check the diff by hand).
6. `docs/proposal.md` line ~351 ("Close-out is resumable") and line ~358 ("Close-out." in the failure section): replace "the last 50 log lines (cut from the redacted log, scanned again and capped at 8 KiB …)" with: the last whole blocks of the readable transcript, about 30 lines, never cut mid-block unless one block is longer than the limit, scanned again and capped at 8 KiB, withheld if the scan flags or fails; the link points at the readable `.log`. Change "last 50 redacted log lines" the same way. Also grep `docs/site/*.md` for "50 log lines" and fix any hit (none found at triage time).

Wording for the comment: heading "Last log lines:"; withheld text stays "Log tail withheld."

### Network inputs
None.

### Test plan
Command: `go test ./internal/closeout/...`, then `make lint test`.
- `internal/closeout/prepare_log_test.go` `TestPrepareLogTail` (table: claude, kimi, using `claudeStream` and `kimiStream`): `Plan.Tail` is non-empty, contains the last tool/text content, and holds no `"type"`, `"role"` or other raw JSON object (check no line starts with `{`).
- `TestTailWholeBlocks`: a stream with many tool calls plus results. The tail has at most about 30 lines, starts at a block boundary (first line is a `[HH:MM:SS]` stamp or `●`, never an indented `⎿` line), and a tool call and its result stay together.
- `TestTailSingleLongBlock`: one assistant text block of 100 lines gives the last 30 lines with a leading `…`.
- `TestTailLegacyJSONLOnly`: a log of claude JSONL without any readable file gives a rendered tail, not JSON.
- `TestTailUnparsedLineVerbatim`: a non-JSON last line appears in the tail.
- `TestTailScanFailsClosed`: fake redactor flags or errors on the second `Text` call (the excerpt), so `Tail == ""` and `TailWithheld` is true; the `.log` is still committed if only the excerpt scan failed.
- `internal/closeout/comment_test.go`: add `failed_claude_tail` and `failed_kimi_tail` cases to `TestRenderComment` whose `Plan.Tail` is rendered transcript text. Goldens go in `testdata/comments/`. Keep `failed_tail` for sanitising (fence, ping, forged marker).
- `internal/closeout/cause_test.go:49,65`: update the "Last 50 log lines:" expectation and the 50+6 line bound to 30 lines.
- `paths_test.go:139`: check it still passes (tail contains `~/.ard`).
Edge cases: empty log (no tail), invalid UTF-8, a tail over 8 KiB.

### Risk
Low. The change is confined to `internal/closeout` and docs. It touches security-sensitive code (the redaction scan before posting), but only adds a stricter second scan over text that already passed. No protected paths, interfaces or migrations. `Plan.Tail` is persisted in the close-out record (`closeout.go` record version 1); the string type is unchanged, so replay of old records still works (an old record may show the old 50-line text under the new heading, which is harmless).

### Size
M (about 200 changed lines, including goldens).
Files: `internal/closeout/prepare.go`, `internal/closeout/comment.go`, `internal/closeout/prepare_log_test.go`, `internal/closeout/comment_test.go`, `internal/closeout/cause_test.go`, `internal/closeout/testdata/comments/*.golden`, `docs/proposal.md`.
