---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is a docs-only update to the four role pages under docs/site/roles/. It covers role-file names, the needs-network status, reviewer and worker report fields, and the repo context docs, and each claim must be checked against the code and docs/proposal.md. The engineer plans and implements it. No code or interface changes are needed.

## Routing
- triage:engineer: check each claim against the code and the proposal, and list the exact edits for index.md, triage.md, workers.md and reviewers.md.
- worker engineer: edit the docs pages (and mkdocs.yml only if a new page is added).

## Open issues
- Only the engineer triage role exists in this repository. No product-manager, designer or documentation-planner roles are present, so the engineer plan covers the whole scope.
- Overlapping docs issues are open: #948 (configuration.md), #955 (security.md) and #950 (roles/scanners.md). Keep this change to the four pages named here to avoid conflicts. Do not document the keys command from #872 until that issue merges.
