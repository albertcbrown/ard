---
role: engineer
status: done
attempt: 1
---
Detects roles whose Dockerfile builds `FROM` the agent image when no agent image is configured, reports them in `ard config check`, and skips them in `ard serve` instead of failing every job. The starter `security-review` Dockerfile now declares `ARG AGENT_IMAGE` before the first `FROM`. The implementation is already in the branch from the earlier round; this round changes no code.

## Changes
- No new edits in this fix round. The earlier commit holds the whole change: config parser and `Skipped` roles, `config check`, serve loader, command center, `ard init` and `U` dialog, starter Dockerfile, and docs.

## Testing
The previous run of `make lint test` failed only in `internal/docscheck` (`TestRealDocsCommandsExist`: `cli.md:3: "ard" has no flag --help` and `cli.md:15: unknown command "ard help"`). All other packages passed. I extracted the parent commit (before this change) into a temp directory and ran `go test ./internal/docscheck` there. It fails with the same two messages, so this change did not cause the failure.

## Open issues
- `TestRealDocsCommandsExist` fails without this change. The checker does not know the `--help` flag or the `help` command on cobra's default help, and `docs/site/cli.md` (not touched here) mentions both. It needs a separate fix in `internal/docscheck` or `cli.CommandPaths`.
