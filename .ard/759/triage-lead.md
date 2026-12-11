---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is a small display change to the stage cards in the command center's Issues view. It stays inside the UI package: drop a role's stage prefix when the stage matches the card's column, regenerate the stage goldens and update the card description in the proposal doc. One engineer plan and the engineer worker are enough.

## Routing
- triage:engineer: find where the card's role string is built today, use one column-placement mapping for the prefix rule, and plan the table test, golden regeneration and doc update.
- worker engineer: the code change in internal/ui, its tests and goldens, and the docs/proposal.md edit.

## Open issues
- The code has moved since the issue was filed. In internal/ui/stages.go the cards now set a Worker field from the role (the #742 card format seems to have landed), and the line numbers the issue gives no longer match. The engineer should check what the role string holds at that point now (with or without the stage prefix) before planning the change.
- Queued work is placed by its own check on the class string, not by stageOf. The plan should make the prefix rule follow the column the card actually lands in, so the two can't drift apart.
- Only triage:engineer exists, so no product-manager, designer or documentation-planner input is available for this user-visible change. The eng-review reviewer runs on the pull request as usual.
