---
role: engineer
status: needs-human
attempt: 1
---
Bumping pflag to v1.1.0 compiles and passes `make lint test`, but it changes the `--help` output users see, which the plan says to stop and report for a maintainer decision. No change is kept.

## Open issues
- With v1.1.0, bool flags print as `--dry-run[=true|false]`, `-h, --help[=true|false]` and `-v, --version[=true|false]`, and the column alignment of every flag line shifts. v1.0.9 printed `--dry-run`, `--help` and `--version`.
- The go.mod and go.sum change itself was clean (pflag lines only). A maintainer should decide whether to accept the new help format, or hold the bump until pflag restores the old format.
