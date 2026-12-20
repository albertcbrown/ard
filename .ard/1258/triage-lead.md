---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The issue is a bug fix in the serve command's loop selection. The costs and disk loops are registered but missing from the known loop lists, so any loop filter drops them. The fix is small and stays inside internal/servecmd and internal/cli, plus the docs it names, so only the engineer needs to plan it.

## Routing
- triage:engineer: steps for adding the two names to both loop lists, keeping them always on when a loop filter is given, the help text, the selectLoops test, and the operations.md and proposal doc updates.
- worker engineer: code change with unit tests and doc updates.

## Open issues
- Issue #1260 also rewrites the loop descriptions in docs/site/operations.md. The two PRs will likely conflict in that file, so a maintainer may want to land them one after the other.
- The fix adds two names to the loop list that serve's help prints. No triage designer or documentation-planner role exists in this repository, so the engineer's plan covers the help text and docs.
