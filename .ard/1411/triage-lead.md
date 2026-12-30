---
role: lead
status: blocked
attempt: 1
---
This is stage 2 of the five-stage needs-human reports split under #1375: it stores the four report parts with the close-out record in internal/state, with a schema migration. The split planned for the parent issue says this stage depends on stage 1 (#1410), which is still open. Stage 1 defines the four headings and how close-out parses them, so the storage shape cannot be settled until it lands.

## Routing
None while blocked. When #1410 lands, route as:
- triage:architect: a change to stored data (new columns or table plus a migration in internal/state) that later stages read.
- triage:documentation-planner: the issue asks for updates to docs/proposal.md and the docs site.
- triage:engineer: implementation steps, the migration and the test plan.
- worker engineer: code, migration and docs change with tests.

## Open issues
- Waits on #1410 (needs-human reports, stage 1). #1412 (stage 3, the digest) depends on this issue in turn.
- No reviewer in .ard/config.yaml has a when: rule, so every reviewer will run on the pull request without extra routing.
