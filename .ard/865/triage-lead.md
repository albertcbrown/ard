---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Stage one of the key map work: a new file in the internal/ui package that holds an action registry, key-name parsing and validation, a resolver, and conflict detection, all with table tests. Handlers and config loading do not change, so the change stays in one package and has no user-visible effect. The engineer can plan it alone.

## Routing
- triage:engineer: list every action the current handlers use (keys.go, help.go and the screen files) with today's default keys, then plan the parser, resolver and conflict checks and the table tests, following the key-name table in the parent design issue.
- worker engineer: add the new keymap code and its tests inside internal/ui, with no handler or golden changes.

## Open issues
- The key-name table and the enter/esc rules are in the parent design issue 795, not in this issue. The planner should take them from the existing .ard/795/ plan files or fetch that issue (the engineer role has network access).
- The owner's decision on a per-user key file applies to stage 2 (config loading), not to this stage. It is noted here so the registry's scope names stay stable for that stage.
