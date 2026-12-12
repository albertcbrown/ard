---
role: engineer
status: done
attempt: 1
---
Plans a per-role Jobs table on the dashboard: session job counts from one `CountEndedSince` call, session/24h/7d/30d spend in S/M/L width bands, no running lines, `N jobs` in the title and inert enter. Size L, risk low to medium (the `StateSource` interface and many goldens change).

## Open issues
- Adding `CountEndedSince` to `StateSource` means updating every test fake.
- The exact footer/hint location for the Jobs box was not pinned down; the worker should grep for it.
