---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This reworks the command center's help, footers, key map, prompts and toasts so each view lists only the keys that work there, starting with the Issues view. The owner's comment widens it to every view and the detail and job pages, and answers the open questions. The enter change it depends on (#741) and the rename (#740) have already landed, so the work can start now. It goes to the engineer for a plan and then the engineer worker.

## Routing
- triage:engineer: plan the per-view help sections, the footer and key-map changes on view 2 (w, n per column, o on PR cards, the toasts), prompts drawn over the board, the key-consistency and golden tests, and the update to docs/proposal.md.
- worker engineer: a UI-only change in internal/ui with tests and docs. It needs no GitHub access beyond the existing effect layer.

## Open issues
- Scope: the owner's comment widens the issue from view 2 to every view and the detail and job pages. That makes the change much bigger. The engineer may want to do view 2 in full and split the other views into follow-ups, if that fits the owner's decision.
- Sequencing: #744 (filters, search) and #745 (reload) are still in triage. The f, F, / and R help rows are added by whichever issue lands second, so the plan should not expect those keys to exist yet.
- No product-manager, designer, architect or documentation-planner triage roles exist in this repository, although this is a user-visible UI change. The body's PM review and the owner's answers stand in for those roles.
