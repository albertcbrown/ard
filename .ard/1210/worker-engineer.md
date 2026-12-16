---
role: engineer
status: done
attempt: 1
---
Bumps github.com/spf13/pflag from v1.0.9 to v1.1.0, as the scanner finding asks.

## Changes
- go.mod, go.sum: pflag v1.1.0 only; `go mod tidy` changed nothing else. No code changes were needed.

## Testing
Ran `make lint test`; all pass. No tests or docs quote the old `--help` format.

## Open issues
- The `--help` output now shows `[=true|false]` on bool flags and a wider flag column. A maintainer accepted this on the issue.
