---
role: product-manager-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/roles/agents/main/prompt.txt"
    line: 12
    severity: low
    message: |
      The persona reads `.ard/agents/main/rules.md`, but the planned session design puts `rules.md` in the session's working directory, so the owner's rules could be silently skipped.
      The design in `.ard/1388/plan.md` says the controller copies `rules.md` into `data/` (the cwd) and confines file tools to it and `notes/`. Because the step says "if it exists", a wrong path fails without notice. Nothing runs the persona yet, but adopters will commit this file, so a later fix shows up as starter drift. Name the file as `rules.md` here, or make sure the session slice exposes this path.
  - file: "internal/initcmd/body.go"
    line: 84
    severity: low
    message: |
      The init PR text reads "add `.ard/PRODUCT.md`, `.ard/VISION.md` and `.ard/TECH_STACK.md` and `.ard/agents/`".
      The doubled "and" makes the list of paths harder to follow. Write "`.ard/PRODUCT.md`, `.ard/VISION.md`, `.ard/TECH_STACK.md` and `.ard/agents/`".
  - file: "docs/proposal.md"
    line: 613
    severity: low
    message: |
      The "Role files are human-owned" sentence lost a comma: "`.ard/TECH_STACK.md` every role directory and the operator persona directory".
      Add the comma after `.ard/TECH_STACK.md`.
  - file: "internal/config/discover.go"
    line: 345
    severity: info
    message: |
      A repository that already has `.ard/agents/main/` without a `prompt.txt`, or another directory under `.ard/agents/`, now fails to load its config.
      Before this change the command center only checked that the directory existed. The plan's design asks for these errors, so no change is needed.
---
All four acceptance criteria are met and nothing out of scope changed: this repository's own `.ard/agents/` and `.ard/config.yaml` are not in the diff. The findings are non-blocking, so approved. Tests were read, not run.

## Acceptance criteria
- AC1 met: the starter tree is embedded (internal/roles/roles.go), `ard init` accepts the `agents/main` paths (internal/committer/init.go, starterTree in internal/initcmd/initcmd_test.go), and drift classifies the persona files, reporting missing ones as notices (internal/starterdrift/drift.go).
- AC2 met: `overrides: agents/main` parses with `model`, `timeout`, `max_budget_usd` and `budget_usd_per_day`, and rejects other keys or a missing directory (internal/config/load.go).
- AC3 met: the existing worker guard refuses everything under `.ard/` (internal/committer/codepath.go), and test cases for the persona files were added.
- AC4 met: docs/proposal.md covers the tree and protected paths, and getting-started, operations and configuration are updated.

Criteria from the issue body; the plan has no Requirements section.
