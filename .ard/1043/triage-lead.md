---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Changes the log tail in failed, retry and limited close-out comments so it shows the last whole blocks of the rendered transcript instead of cut-off raw JSON lines. The rendered text is scanned again before it goes in the comment, and the proposal doc is updated. The change stays inside internal/closeout and docs. Part 2, which it depends on, has already merged (commit bd93841, PR #1114), so the work can start now.

## Routing
- triage:engineer: steps for building the tail from whole rendered blocks in internal/closeout (prepare.go and comment.go), the fallback for legacy logs that only have JSONL, the second redactor text scan that fails closed, comment goldens for claude and kimi, and the docs/proposal.md update.
- worker engineer: code change with tests and a doc update. Network access isn't needed.

## Open issues
- This changes what the close-out comment shows users. There's no product-manager, designer or documentation-planner triage role in this repository, so the engineer's plan has to cover the comment's wording and the docs/proposal.md text.
- #1102 (lint findings in internal/closeout) and #1121 and #1110 (both touch docs/proposal.md) may conflict with this change when merging.
