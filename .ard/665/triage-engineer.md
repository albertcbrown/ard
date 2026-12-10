---
role: engineer
status: done
attempt: 1
---
Moves the UI-mode decision, serve.log and the tee'd logger ahead of dependency building in `runServe`, passes that logger to the GitHub client, effect layer and redactor, swaps the default slog logger and redirects stderr only while the UI runs, and adds tests with the UI forced. Size M, risk medium because it swaps process-wide state.

## Open issues
- Forcing the UI in a test needs a new seam (a replaceable UI runner and UI-mode check) because the existing check requires a real terminal.
- Go runtime panic traces write to fd 2 directly and so still reach the terminal; the plan relies on this.
