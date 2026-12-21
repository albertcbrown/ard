---
role: engineer
status: done
attempt: 1
---
Refreshes the plan against main: a dashboard notice for starter drift and a remappable `starter_update` key (default `U`) that opens the `ard-init` PR through a shared `internal/initcmd` core, `committer.Init` and the effect layer. Size L, risk medium.

## Open issues
- The plan refactors `initcmd.run` so the CLI and the command center share one code path; existing initcmd tests must stay green.
- The optional status-issue comment is planned once per drift set; a maintainer may drop it if unwanted.
- docs/proposal.md and internal/servecmd are touched by other open plans, so expect rebases.
