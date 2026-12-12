---
role: engineer
status: done
attempt: 1
---
Adds a small stage-to-column rule in the command center's Issues view so a role's stage prefix is kept only when it differs from the card's column, with a table test, regenerated goldens and a proposal doc update. Size S to M, risk low.

## Open issues
- The code has moved on: cards already show the bare role (the new card format landed), so the plan only adds the keep-prefix-when-different rule rather than removing a prefix.
- Queued cards are placed by a class-string check, not the stage mapping; step 3 extracts that check so the rule follows the actual column, and the worker must confirm what the class values are.
