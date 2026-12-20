---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This changes `ard init` so it looks for marker files in the target tree, writes a matching worker test command, comments out the Go-only starter scanners when the tree has no go.mod, and prints a summary of what it found. The scope is clear and stays inside the init command and its embedded starter template, plus three docs pages. Engineer is the only triage role in this repository, so it plans the work, and the engineer worker implements it.

## Routing
- triage:engineer: plan the detection logic in internal/initcmd, how the starter template in internal/roles/config.yaml gets rendered with the detected `tests:` value and with commented-out scanner overrides, the summary output in normal and `--dry-run` mode, the table-driven fixture tests, and the three doc updates.
- worker engineer: code change in internal/initcmd and the starter template, plus tests and docs.

## Open issues
- This changes the starter template under internal/roles/, not this repository's own .ard/config.yaml, so the rule that agents may not change ard configuration does not apply.
- Re-running `ard init` must leave existing edited files alone. The plan should reuse the existing lock logic in internal/initcmd/lock.go and not add a second mechanism.
- This issue supports VISION.md (Phase 3, a second repository). It does not conflict with any non-goal in PRODUCT.md.
- No product-manager, designer or documentation-planner triage role exists, so the engineer's plan also has to cover the new output messages and the doc updates.
