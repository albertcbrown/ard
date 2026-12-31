---
role: engineer
status: done
attempt: 1
size: L
risk: medium
---
Rechecked the existing implementation plan against current main and kept it. It adds a shared Tests section to the plan format, with close-out write and merge support, a pure parser in internal/triage, a bad-tests gate check, starter prompt changes and docs. Size L, risk medium because it changes the close-out merge and the fan-in gate.

## Open issues
- The close-out merge has no base copy, so the plan has commit compute which owned sections the job changed; a maintainer may prefer another approach.
- The repository's own prompts under .ard/triage/ are human-owned, so they must adopt the new starters before this takes effect here.
- Other open issues also edit docs/proposal.md and the starter prompts, so expect rebase conflicts.
