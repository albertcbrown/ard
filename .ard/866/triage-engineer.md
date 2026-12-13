---
role: engineer
status: done
attempt: 1
---
Moves the stage 1 key parser and resolver into a leaf package so `internal/config` can use it, adds the `keyboard:` block and the untracked `.ard/config.local.yaml` (merged local, then repo, then defaults), and wires validation into config load, `ard serve` and the config check. It also covers the guards, `.gitignore` handling in the repo and in `ard init`, the template example, docs and tests. Size L, risk medium.

## Open issues
- The import cycle is settled by moving the parser to a new `internal/keymap` package; the architecture test and docs/layout.md may need the new allowed import.
- `ard init` can currently only propose `.ard/` paths. Adding the target `.gitignore` line needs `CheckInitPath` widened by exactly one root path, which is security-relevant; a maintainer may want to review that step.
- `ard serve` reads config from origin/main snapshots, so the local file is read from the operator checkout separately (new `LocalDir` option) and never enters a snapshot or worktree.
- Stage 3 (`ard config keys`, with sources) is out of scope here.
