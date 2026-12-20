---
role: engineer
status: needs-human
attempt: 1
---
No plan was written. Part of the request, skipping the Go-only starter scanners by commenting out their overrides, would not stop them from running, so a maintainer has to decide how they are switched off. The rest (detecting the test command, the summary output, the docs) is clear and would be about size M, risk low.

## Open issues
- Roles are discovered from directories under `.ard/scanners/` (`discover` in `internal/config/load.go`). The `overrides:` entries only tune a role that already exists. Commenting out the lint, missing-tests and docs overrides would leave the directories in place, so those scanners would still run daily with built-in defaults (4h interval). The request also keeps the role directories. A maintainer should pick one:
  1. Add a config key that disables a scanner (new public config surface; needs the config docs, `keys.go`, `load.go` and tests), and have `ard init` write it for non-Go trees.
  2. Do not write the Go-only role directories for a tree without `go.mod`. This breaks the request that the directories are still written, and it interacts with the lock and "dropped" logic in `internal/initcmd/plan.go`.
  3. Accept that the scanners keep running and only print a notice.
- Re-run rule: `plan()` in `internal/initcmd/plan.go` marks a `config.yaml` whose hash equals its lock entry as an update. A rendered, detected `tests:` would then be rewritten on re-run unless the existing file's `tests:` value is carried into the render. The plan should do that: detect only when `config.yaml` is absent on main or in the tree.
- Detection input differs by mode: local mode reads the working tree (`runLocal` in `internal/initcmd/local.go`). `--pr` mode reads only an `ExportPaths` snapshot of main (`run` in `internal/initcmd/initcmd.go`), so the marker files (Makefile, go.mod, package.json, and so on) must be added to the exported paths.
- Once decided, the starter template is `internal/roles/config.yaml`, line 72 for `tests:`. `starter()` embeds it verbatim, so it needs a render step. The test command is `make lint test`.
