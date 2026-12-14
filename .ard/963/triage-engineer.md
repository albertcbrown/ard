---
role: engineer
status: done
attempt: 1
---
Refreshed against main: the earlier plan still holds. It adds a runtime budget override that the claim gate, notice and snapshot read, plus `]` and `[` dashboard keys that move today's cap by $10 and wake the loops. Two details were corrected: the config screen has no budget row today, so the plan adds one. Size L, risk medium because it changes the spend gate.

## Open issues
- A maintainer should confirm the two choices: ceiling 2× the configured cap, and clearing at local midnight.
- The runtime cap can differ from the committed one; the override is never written to the config file.
- Open issue 971 also edits docs/proposal.md and internal/ui, and 908 and 952 edit docs/proposal.md and internal/keymap/keymap.go, so merge conflicts are possible.
