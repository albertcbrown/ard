# Plan for #1152

## Implementation

### Steps
1. Edit `internal/agent/display_test.go` (package `agent_test`, already imports `strings`, `testing`, `agent`). Add table-driven `TestPlainOrMalformed`, `TestHeadLines` and `TestResultPreview`, following the style of `TestSummary`. No production code changes.
2. `TestPlainOrMalformed`: calls `agent.PlainOrMalformed([]byte(in))`; checks one `DisplayLine` with the wanted `Kind` and `Text`.
3. `TestHeadLines`: calls `agent.HeadLines(s, n)`; checks lines and `more`.
4. `TestResultPreview`: calls `agent.ResultPreview(body, max)`; checks lines and `more`.
5. Run `go test ./internal/agent/` then `make lint test`.

### Network inputs
None.

### Test plan
File: `internal/agent/display_test.go`.
- PlainOrMalformed: `plain text` -> KindPlain "plain text"; `{"broken` -> KindMalformed; `  {x}\r\n` -> KindMalformed, Text trimmed of trailing whitespace (`  {x}`); `` (empty) -> KindPlain "".
- HeadLines: "" -> nil, 0; "a\nb" n=5 -> [a b], 0; "a\nb\nc\nd" n=2 -> [a b], 2; "a\r\nb\r\n" n=2 -> [a b], 0 (CRLF and trailing newline trimmed); exactly n lines -> all, 0; "\n\n" -> nil, 0 (covers the empty early return, the uncovered statement).
- ResultPreview: "" and "  \n " -> ["(empty)"], 0; "a\nb\nc" max=2 -> [a b], 1; "a" max=3 -> [a], 0.
- Command: `go test ./internal/agent/` and `make lint test`.

### Risk
Low: test-only change in one package, no public interface or protected path touched.

### Size
S, under 50 changed lines... realistically about 90 lines, so M. Files: `internal/agent/display_test.go`.
