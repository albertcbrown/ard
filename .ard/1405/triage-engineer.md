---
role: engineer
status: done
attempt: 1
size: L
risk: medium
areas: [data-loss]
blocked_by: [{issue: 1376, kind: overlap, why: "both edit docs/proposal.md and the starter engineer prompt"}]
---
Adds the shared Tests section to the plan format: a reserved config name, close-out write and merge support for several owned sections, a pure parser in internal/triage, a bad-tests gate check, starter prompt changes and docs. The plan has nine steps with table-driven tests. Size L, risk medium because it changes the close-out merge and the fan-in gate.

## Open issues
- The close-out merge has no base copy, so the plan has commit compute which owned sections the job changed; a maintainer may prefer another approach.
- The repository's own prompts under .ard/triage/ are human-owned, so they must adopt the new starters before this takes effect here.
- Expect rebase conflicts with the other open issue that edits docs/proposal.md and the starter engineer prompt.
