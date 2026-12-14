---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Fixes two `ard serve` help strings in `internal/cli/cmd_serve.go`. The `--ui` text should stop calling the command center read-only, and the `--loops` text should list every registered loop, ideally generated from the loop registry so it cannot drift, with a test either way. This is a narrow change in one package, so it only needs the engineer.

## Routing
- triage:engineer: find where loops are registered, decide whether the `--loops` list can be built from that registry or needs a hard-coded list with a test, check the list of actions the command center takes against the code, and plan any golden updates.
- worker engineer: help-string change in `internal/cli` with a test and updated goldens.

## Open issues
- The issue's generic rules say "docs only" but also allow code changes when the item asks for them. This item does ask: it changes code (help strings), not `docs/site/`.
- The issue's list of loops and command center actions comes from an unchecked audit. The plan should follow the code wherever they differ.
- Other open issues also touch `internal/servecmd/serve.go`, but not `internal/cli/cmd_serve.go`, so no conflict is expected.
