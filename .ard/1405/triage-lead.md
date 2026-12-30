---
role: lead
status: done
attempt: 1
next: [triage:architect, triage:product-manager, triage:documentation-planner, triage:engineer]
worker: engineer
---
This is the first stage of the test-first series under parent #1372. It adds a tests section to the plan format, parses and validates the test names in internal/triage, and sends docs-only and config-only issues straight to the engineer. It changes a stored plan format and documented triage behaviour, so the architect, product-manager and documentation-planner add to the plan before the engineer writes the steps.

## Routing
- triage:architect: a new plan.md section is a change to stored data that later stages (2/5 to 5/5) build on, and the parsing rules and the docs-only routing decision affect more than one package.
- triage:product-manager: user-visible change to what the plan shows maintainers and to how some issues are routed; it should keep this stage's scope apart from stages 2 to 5.
- triage:documentation-planner: the proposal's triage plan format and the docs site change.
- triage:engineer: implementation steps and table-driven tests in internal/triage.
- worker engineer: Go code, tests and docs change.

## Open issues
- Stages 2/5 to 5/5 (#1406 to #1409) depend on the plan format this stage defines, so they should wait for it. Stage 5/5 (#1409) is the one that updates the starter prompts.
- The repository's own .ard/triage/ prompts are owned by humans, so the worker may not edit them. If the lead writing the tests section or the docs-only routing needs a prompt change, this stage should change only the starters under internal/roles, or leave prompts to #1409. A maintainer then adopts the new starters.
- #1376 also edits docs/proposal.md and the starter engineer prompts. The engineer should check for overlap.
