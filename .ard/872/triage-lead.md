---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This stage is no longer blocked. Every earlier key map stage is now on main: 1/5, 2/5, 3/5a to 3/5d and 4/5. This last stage adds the `ard config keys` subcommand, documents the action names and the local config file, and adds a test that rejects key string literals in the UI key handlers. Only the engineer triage role exists here, so it writes the whole plan.

## Routing
- triage:engineer: plan the `ard config keys` command in internal/configcmd, with output in config syntax and a source for each entry (default, repo, local). Also plan the doc updates in docs/proposal.md and docs/site/configuration.md, and an arch or grep test over internal/ui with an allowlist for the fixed input-mode and prompt keys.
- worker engineer: code, docs and tests. The tests are a command output test with sources, and the arch test, which must pass on main and fail on a planted literal.

## Open issues
- A quick search of internal/ui still finds a few key-name literals in switch arms, for example the help screen's paging keys in help.go. The engineer should either move each one onto an action or put it on the test's allowlist with a reason.
- Open issues 903 and 904 also change internal/ui key handling and internal/keymap. Whichever lands later must keep the arch test green, and the docs must name any actions those issues add.
- An earlier automated comment on this issue says the issue text changed after admission. A maintainer re-admitted it, so this run uses the current text.
