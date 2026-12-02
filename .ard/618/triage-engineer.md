---
role: engineer
status: done
attempt: 1
---
Adds a table-driven `TestCommand` to `internal/labels/labelsync/cmd_test.go` that calls `Command` by name through its error paths (bad config, bad or missing repo, missing or conflicting credentials), so it never reaches the network. Size S, risk low.

## Open issues
- The success path of `Command` (`effects.Open`) is not covered, because it would need network access or an injectable opener. The plan covers the error paths only, which is enough for the scanner's "called by name and executed" criterion.
