---
role: engineer
status: needs-human
attempt: 1
---
The change is size XL, so no plan was written: it moves about 130 key-handler `case` arms across a dozen files in `internal/ui` onto an action registry. It also adds a config schema with validation, a per-user config file, help and footer changes, a new CLI command, docs and goldens. Risk is high because it touches every key handler and the config loader.

## Open issues
- Proposed split, each stage its own issue and branch, with the build and goldens passing after every stage:
  1. Registry and key parsing: new `internal/ui/keymap.go` with the action table, key-name parsing and validation, plus table tests. No handler changes yet. Size M.
  2. Config: the `keyboard:` block in `internal/config` with `*config.Error` paths and conflict checks. Also the per-user file merge and the commented `ard init` template example. Size M.
  3. Handlers, in two to four issues by screen group (for example `keys.go` with global and dashboard; `issuelist.go`; `jobpage.go`, `scannerpage.go` and `stages.go`; the rest). Each switches on resolved actions. Size L each.
  4. Help and footers reading the effective keys, plus help goldens with a remapped config. Size M.
  5. `ard config keys` with sources, `docs/proposal.md` and `docs/site/configuration.md`, and the arch or grep test banning key literals in handlers (last, once all handlers are moved). Size M.
- Decision needed from a maintainer: confirm the per-user config file (`~/.ard/config.yaml` or `$XDG_CONFIG_HOME/ard/config.yaml`). It would be the first config ard reads from outside the repository, and it needs a design decision on precedence and trust.
- Stage 2 must leave `.ard/config.yaml` and the other protected paths alone. Stages that need network: none.
