---
role: engineer
status: done
attempt: 1
size: M
risk: low
blocked_by: [{issue: 1376, kind: overlap, why: "edits the same starter prompts and internal/closeout; land it first or rebase"}]
---
Adds a ParseReport function and a promoted decision line in the needs-human comment in internal/closeout. It also adds the four report headings to eleven starter prompts, with tests and three doc edits. Size M, risk low because nothing is stored and a fallback keeps today's comment.

## Open issues
- Plans for other open issues also edit the proposal and internal/closeout, so expect a rebase.
- The prompts under .ard/ are owner-maintained and are not changed here.
