---
role: engineer
status: done
attempt: 1
---
Adds a runtime budget override that the claim gate, the notice and the snapshot all read. It adds `]` and `[` dashboard keys that move today's cap by $10, wake the loops, and show the override in the box and config screen. The plan picks a 2× ceiling and a clear at local midnight. Size L, risk medium because it changes the spend gate.

## Open issues
- A maintainer should confirm the two choices: ceiling 2× the configured cap, and clearing at local midnight.
- The runtime cap can differ from the committed one; the override is never written to the config file.
- Open issue 958 also edits the proposal doc and the budget package, so the two may conflict.
- If the action list in docs/site/configuration.md must list the new key names, issue 948 is also editing that file.
