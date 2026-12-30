---
role: lead
status: done
attempt: 1
next: [triage:architect, triage:documentation-planner, triage:engineer]
worker: engineer
---
This is the fourth slice of the operator pane split: it adds a fifth embedded starter role tree for agents and wires it through init, starter drift, the default protected paths, the worker diff guard and config override parsing. The change only touches the embedded starter and controller code, not this repository's own `.ard/` files, so a worker may make it. The parent issue's design already exists, so the architect confirms how the new tree fits the existing role-tree code and the engineer writes the steps.

## Routing
- triage:architect: a new role tree that spans several packages (roles embed, init, starter drift, config validation, merge defaults, worker diff guard) and changes the default protected paths.
- triage:documentation-planner: the proposal's role-tree and protected-path sections and the getting-started, operations and configuration docs need updates.
- triage:engineer: implementation steps and tests for each acceptance item (init output, drift report, override parsing, diff guard rejection).
- worker engineer: Go code, the starter prompt and rules, tests and docs.

## Open issues
- This repository's own `.ard/agents/main/` directory and its `.ard/config.yaml` entries are human-owned and out of scope. A maintainer adds them after this merges, as the issue says.
- The starter persona draws on the behaviours from issue 1383 and the parent design in `.ard/1388/`. The plan should check that those are settled before the prompt text is written. The tree itself does not need the P1 to P3 slices to land first.
- Designer and product-manager were left out: the design was settled on the parent issue, and this slice adds no new screens, flags or messages.
