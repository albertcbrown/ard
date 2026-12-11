---
role: engineer
status: done
attempt: 1
---
Adds a new internal/timefmt package that resolves the display zone (ARD_TIMEZONE, then display.timezone, then the system zone, then UTC), plus a validated config key and an init template entry. The plan switches the UI, GitHub comments, digest, reaper notes, serve.log and the daily budget boundary to it, while storage stays UTC. Size L, risk medium because the budget day boundary changes.

## Open issues
- Overlaps with #750 and #751, which also change the budget day and spend windows. Land them first or expect conflicts in internal/budget.
- Moving to local midnight changes the digest and budget-notice day keys once at the switch, so one day may repeat or be skipped.
- The step list names `internal/initcmd` for the template by search; the worker should confirm the exact file. The owner must set display.timezone in .ard/config.yaml in a separate human PR.
