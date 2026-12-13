---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Stage 1 of the key map split is now on main: `internal/ui/keymap.go` has the action table, `NormalizeKey`, `ParseKeys` and `NewKeyMap`/`Resolve`. That clears the earlier block. Since then the issue was revised to read a repo-local `.ard/config.local.yaml` that is never checked in, not a per-user home file. The work is a config loader change, validation through the stage 1 resolver, guard updates, `.gitignore` and `ard init` template edits, and tests, so it goes to the engineer.

## Routing
- triage:engineer: implementation steps across `internal/config`, the worker diff guard, the committer path guard, `ard init` and the config check, plus the test plan the issue lists.
- worker engineer: code change with unit tests.

## Open issues
- Import direction: the key parser and resolver live in `internal/ui`, and `internal/ui` probably already imports `internal/config`. The plan must avoid an import cycle, for example by moving the parser into a small leaf package or by having config hold raw key strings that are validated at a layer above both. No architect role exists, so triage:engineer should settle this.
- The local file must never reach job worktrees, agent inputs or commits. The plan should name each place ard copies or reads `.ard/` files and show how each one excludes it. It should also note that `ard serve` reads `.ard/config.yaml` from origin/main, while the local file comes from the checkout ard runs from.
- The issue changes `ard init` template text and config check behaviour, so user docs under docs/site and docs/proposal.md likely need an update. No documentation-planner role exists, so triage:engineer should include docs in the plan.
- The change does not touch `.ard/config.yaml` or other protected paths. Editing this repo's `.gitignore` is allowed. No conflict with PRODUCT.md non-goals: the owner decision limits the local file to `keyboard:` only.
