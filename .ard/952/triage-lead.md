---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Docs-only update to the operator page docs/site/operations.md, covering the pause sources, where logs go, job slots, the leader lock, the low-disk pause, the loop names, the digest and label sync. Each claim must be checked against the code and docs/proposal.md, so the engineer plans which source backs each item before the worker writes it.

## Routing
- triage:engineer: map each listed item to the code or proposal section that backs it, flag any audit claims the code contradicts, and plan the page edits and cross-links (the command center page already exists in docs/site and mkdocs.yml).
- worker engineer: edit docs/site/operations.md, plus links between existing pages and mkdocs.yml if needed; no code changes.

## Open issues
- Overlaps with open issue 959, which completes the --loops list in CLI help, and issue 963, which adds new command center keys. The loop names and keys documented here should match what has merged when the worker runs, and should not describe features from those issues before they land.
- No product-manager, designer or documentation-planner triage roles exist in this repository, so the engineer plan covers the operator-facing wording too.
