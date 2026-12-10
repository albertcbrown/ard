---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This adds an `n` key to the command center. On a loop row it wakes that loop now. On a scanner row it asks for confirmation, then forces that scanner to run once on the next scanners tick. The earlier block is gone: box focus on the dashboard has landed on main (internal/ui/dashfocus.go, from the part 1 split of #718), so the engineer can plan the change and the engineer worker can build it.

## Routing
- triage:engineer: plans the steps across three packages. internal/scanner gets a one-shot run-now set consumed by `Tick` and a `scanner.forced` event. internal/servecmd wires an injected `runNow` the same way `approveFn` is wired. internal/ui gets expanded scanner rows in the Next tick box, the key, the prompt and golden frames. The engineer also plans the docs/proposal.md update and the test plan.
- worker engineer: code change with unit tests, golden frames and the docs update. It runs `make lint test`.

## Open issues
- The last run blocked this issue on box focus, and a maintainer comment then tied it to the part 1 split. That work is now merged on main as f0221a5. If the issue still carries ard:hold, a maintainer should lift it.
- A forced scanner run can spend money. For example, .ard/config.yaml caps the architecture scanner at `max_budget_usd: 2`. The confirmation prompt and the existing pause, limits and `max_open` gates cover that, and the plan should keep all of them in force for forced runs.
- No product-manager, architect, designer or documentation-planner triage role exists in this repository. The engineer's plan has to cover the UI wording and the docs change itself.
