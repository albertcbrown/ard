---
role: lead
status: blocked
attempt: 1
---
This is the last stage of the key map split. The request is clear, but it cannot start until the earlier stages land. The `ard config keys` command needs the action registry and the keyboard config block with the local config file. The no-literals arch test can only pass on main once every key handler in internal/ui uses actions.

## Routing
None while blocked. When it is unblocked, route to triage:engineer and worker engineer. The work adds a command-line subcommand and its output, updates docs/proposal.md and docs/site/configuration.md, and adds an arch test. Only the engineer triage role exists in this repository.

## Open issues
- Waits for #865 (action registry and key parsing) and #866 (keyboard block and the local config file). The new command prints what those two stages add.
- Waits for #867, #868, #869 and #870 (handlers moved onto actions). Until all four land, the arch test cannot pass on main.
- #871 (help, footers and toasts) is not a hard dependency. Landing it first would keep the docs in step with what the UI shows.
- A search of internal/ found no key map or local config code yet, so none of the earlier stages has landed.
