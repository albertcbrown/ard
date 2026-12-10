---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds a confirmed key in the `ard serve` command center that toggles the needs-human label on the selected issue, and on release also clears it from the issue's open ard PR. The action is injected from servecmd into the UI and goes through the controller's effect layer, so it respects dry-run. The change is clear and self-contained, so the engineer plans it and the engineer worker implements it.

## Routing
- triage:engineer: implementation steps across internal/ui (key handling and prompts, including the shift-h key in the pipeline-by-stage view), internal/servecmd (the injected label action using the effect layer and dry-run), golden frames, the GitHub-fake tests and the docs/proposal.md key list.
- worker engineer: code, tests and docs change; `make lint test` is the configured test command.

## Open issues
- This changes user-visible behaviour (a new key, prompts and help text) and the documented key list. No product-manager, designer or documentation-planner triage role exists in this repository, so the engineer's plan has to cover those parts.
- The change does not touch any protected path, so the merge does not wait for a human approval unless the plan changes that.
