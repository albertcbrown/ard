---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A bug fix in the `ard serve` startup path: the UI mode and the serve log need to be set up before dependencies are built, so that the GitHub client, the effect layer, the redactor and the startup lines log to serve.log and the events ring and stop writing over the TUI. The change stays inside internal/servecmd plus the loggers it hands to other packages. The engineer can plan it directly.

## Routing
- triage:engineer: implementation steps for reordering logger setup in runServe and buildDeps, swapping the default slog logger and redirecting stderr while the UI runs, and the runServe test with the UI forced that the acceptance criteria describe.
- worker engineer: Go code change with unit tests.

## Open issues
- This is one slice of the parent command-center issue. The PR should stay limited to the logging and stderr fix.
- Redirecting the process's stderr for the UI's lifetime affects the whole process. The plan should show how startup errors and panics still reach the terminal, and that `--no-ui` output does not change.
- No product-manager, architect, designer or documentation-planner triage roles exist in this repository, so only the engineer plans this.
