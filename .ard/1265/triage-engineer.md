---
role: engineer
status: done
attempt: 1
---
Plans a dashboard notice for starter drift and a remappable `starter_update` key (default `U`). The key reuses the `ard init --pr` path through a new exported core in `internal/initcmd`, the committer and the effect layer, with a confirm dialog, the existing-branch refusal, an event and a toast. Size L, risk medium.

## Open issues
- The plan refactors `initcmd.run` so the CLI and the command center share one code path; existing initcmd tests must stay green.
- The optional status-issue comment is planned as once per drift set; a maintainer may drop it if the noise is unwanted.
- docs/proposal.md and internal/servecmd are also touched by other open plans, so expect merge conflicts.
