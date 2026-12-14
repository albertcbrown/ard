---
role: engineer
status: done
attempt: 1
---
Moves the transcript grouping out of the UI into a new pure package, `internal/agent/transcript`, which renders plain text with `[HH:MM:SS]` stamps in a given zone. The Claude displayer now parses event times, and the UI styles the package's blocks instead of grouping on its own.

## Changes
- `internal/agent/display.go`: fixed the `Time` comment; added optional footer fields on done lines (status, turns, duration, input/output/cache tokens, cost, result).
- `internal/agent/claude/display.go`: parses `timestamp`, else `written_at`, into `Time` for every line (zero when absent or malformed), and fills the footer fields. `internal/agent/kimi/display.go`: doc comment only, Kimi lines keep a zero time.
- `internal/agent/transcript/`: `Builder`/`Build` (the grouping moved from the UI, with a last-known-time carry for zero-time lines) and `Render`. Options: `Loc` (nil is UTC), `ResultLines` (default 20), `ToolLines` (default 5). Nothing is filtered or redacted.
- `internal/ui/transcript.go`, `logtab.go`, `internal/servecmd/agentlog.go`: the UI calls the Builder and styles each block, with a time column from the UI zone. `AgentLine` gained `Time` and the footer fields. The UI still uses 4 result lines.
- Fixtures: timestamps added to `claude/testdata/synthetic_transcript.jsonl`; UI goldens regenerated; new `transcript/testdata/{claude,kimi}.jsonl` and goldens.
- `docs/proposal.md` (log viewing, the no-time sentence) and `docs/layout.md` (new package).

## Testing
`make test` passes. `make lint` ran `go vet` and printed one gofmt parse error for `internal/roles/testdata/docs/skips/src/_x.go`, a file my change does not touch. New tests: renderer goldens for both agents (tool error, truncation marker, thinking, controller text, unparsed line, footer), zone, last-known-time inheritance, the result-lines option, no-filter, edge cases, and displayer time and footer tests.

## Open issues
- UI goldens differ by more than the stamps: the time column shifts the wrapped text and continuation lines right by 10 columns so the gutter stays aligned. Content is otherwise the same.
- The Kimi golden has no stamps, since Kimi events carry no time and no earlier time is known. The UI falls back to the entry's refresh time there.
- `rate_limit_event` yields no display line today, so it stays out of the output.
