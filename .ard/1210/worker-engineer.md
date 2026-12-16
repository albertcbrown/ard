---
role: engineer
status: needs-human
attempt: 1
---
Bumping pflag to v1.1.0 compiles and passes `make lint test`, but it changes the user-visible `--help` output. The plan says to stop and report that for a maintainer decision.

## Open issues
- In `go run ./cmd/ard --help`, every bool flag is now shown with a `[=true|false]` suffix (for example `--dry-run[=true|false]`, `-h, --help[=true|false]`, `-v, --version[=true|false]`). The flag column is also wider, so all the flag lines are re-aligned.
- go.mod and go.sum changed only for pflag. No source changes were needed.
- A maintainer should decide whether to accept the new help format (then re-run the bump), or to hold pflag at v1.0.9, or to restore the old format (for example with `NoOptDefVal` handling in `internal/cli`).
