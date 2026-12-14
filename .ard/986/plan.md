# Plan for #986

## Implementation

### Steps
1. New file `internal/agent/display_test.go`, `package agent_test` (as in `agent_test.go`). No production code changes.
2. Add `TestSummary` (table-driven) calling `agent.Summary(s string, n int) string`; cases below.
3. Add `TestResultSummary` (table-driven) calling `agent.ResultSummary(s string) string`; cases below.
4. Run `go test ./internal/agent/...`, then `make lint test`.

### Network inputs
None.

### Test plan
File: `internal/agent/display_test.go`. Command: `go test ./internal/agent/ -run 'TestSummary|TestResultSummary' -cover`, then `make lint test`.

TestSummary:
- short: "hello", 10 -> "hello"
- exact length: "hello", 5 -> "hello"
- truncated: "hello world", 5 -> "hell…"
- multi-line: "first\nsecond", 20 -> "first"
- CRLF: "first\r\nsecond", 20 -> "first"
- leading blank lines and spaces: "\n\n  first\nsecond", 20 -> "first"
- multibyte runes: "héllo wörld", 6 -> "héllo…" (cut by runes, not bytes)
- empty and whitespace-only: "" and "  \n " -> ""

TestResultSummary:
- empty: "" and "  \n" -> "(empty)"
- single line: "ok" -> "ok"
- several lines: "a\nb\nc" -> "a (3 lines)"
- trailing newline not counted: "a\n" -> "a"
- long first line: "x" repeated agent.MaxArg+20 -> 79 x's plus "…"; checks the cut at MaxArg runes
- long multi-line: long first line then "\nb" -> the cut line plus " (2 lines)"

### Risk
Low. Test-only, no public interface, migration, concurrency or security code touched. No protected path from merge.protected_paths (`.github/`) is touched.

### Size
S (about 80 changed lines). Files: `internal/agent/display_test.go` (new).
