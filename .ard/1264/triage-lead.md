---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Moves the starter-file classification out of `ard init` into a reusable, read-only check. That check then reports drift between the repository's `.ard/` role files and the built-in starters in `ard serve`, `ard setup` and `ard config check`. The request is clear and only reads `.ard/`, so it goes to the engineer for a plan and then to the engineer worker.

## Routing
- triage:engineer: plan the extraction from `internal/initcmd`, the drift states, the version guard and severity rule, the wiring into serve, setup and config check, the `docs/proposal.md` update, and the tests.
- worker engineer: Go code change across the init, serve, setup and config-check paths, with table-driven tests and a docs update.

## Open issues
- The change spans several packages and adds new command output, which would normally go to the architect, designer and documentation-planner. Those triage roles do not exist in this repository, so the engineer's plan has to settle the package placement and the wording of the starter row.
- The change only reads `.ard/` role files and does not modify them, so it does not conflict with the rule that humans own the role directories.
