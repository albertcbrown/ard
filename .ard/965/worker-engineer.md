---
role: engineer
status: done
attempt: 1
---
Adds a Claude Code-style transcript view of the agent log, now the default; `v` cycles transcript → parsed → raw. Non-JSON lines (ard's own `make lint test` output) keep their text instead of becoming `unparsed line` rows.

## Changes
- `internal/agent`: `DisplayLine` gains `Input`, `Detail`, `Body`, `Tokens`; new kinds `done`, `plain`, `malformed`; helpers `HeadLines`, `ResultPreview`, `PlainOrMalformed`. No more `unparsed line`.
- `internal/agent/claude`, `internal/agent/kimi`: fill the new fields (full tool input, Edit/Write detail, full result body, thinking tokens, done footer for the final result); kimi maps plain/malformed lines the same way.
- `internal/servecmd/agentlog.go`: passes the new fields to the UI.
- `internal/ui/transcript.go` (new): transcript renderer (wrapped `●` text, tool blocks cut at 5 lines, `⎿` result previews of 4 lines, collapsed thinking, footer, `── controller output ──` section after the final result, `?` for malformed lines, ASCII glyphs, controller events as dim rows). `logtab.go`, `jobpage.go`, `model.go`: `logMode` replaces the raw flag; the parsed view shows plain and malformed text; transcript always wraps, so sideways scroll is a no-op there; the marker names the mode.
- Help text, footers, keymap description, `docs/proposal.md` (Log tab and job page bullets) and two docs/site pages updated.
- Fixtures `synthetic_transcript.jsonl` for claude and kimi; goldens `transcript-80/120.golden`; other goldens regenerated for the footer and help wording.

## Testing
`make lint test` passes. New tests: both adapters on the fixtures (plain, malformed, heredoc input, Edit/Write detail, error body, tokens, footer), transcript goldens at 80 and 120 columns, content/edge cases (header once, no header without a final result, empty result, CRLF, wide runes, long token, ASCII, collapsed thinking), the mode cycle and the parsed view's plain text. Existing parsed-view tests now set parsed mode explicitly.

## Open issues
- The controller writes no step marker, so the header is always `── controller output ──`, not `── tests: <cmd> ──`.
- A finished job's page still shows the committed log file as text (as before); the transcript applies to the live job log and the Log tab.
- Not added: servecmd passthrough test and a live-append test through `mergeTail` in transcript mode.
