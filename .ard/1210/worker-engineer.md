---
role: engineer
status: needs-human
attempt: 1
---
Bumping pflag to v1.1.0 compiles and passes `make lint test`, but it changes user-visible `--help` output, which the plan says to stop and report for a maintainer decision. The code edits are left as they are.

## Open issues
- With v1.1.0, `ard --help` shows bool flags as `--dry-run[=true|false]`, `-h, --help[=true|false]` and `-v, --version[=true|false]`. The flag column is also re-aligned. Under v1.0.9 they show as `--dry-run`, `-h, --help` and `-v, --version`.
- A maintainer should decide whether to accept the new help text (and update any docs or golden output), hold the bump, or restore the old look in the CLI.
- The bump itself changed only `go.mod` and `go.sum` (pflag lines). `go mod tidy` touched nothing else, and `internal/cli/commands.go` needed no changes.
