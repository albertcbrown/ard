---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lts scanner reports that the docs site's pymdown-extensions lower bound trails the latest minor release. The fix is a one-line bump of the floor in the docs site requirements file. Only the engineer needs to plan it.

## Routing
- triage:engineer: confirm 14.1 is the latest release and works with the pinned mkdocs and mkdocs-material versions, and plan a docs site build as the check.
- worker engineer: raise the lower bound in docs/site/requirements.txt (the engineer role has network access to check the release).

## Open issues
- This is a regression of an earlier upgrade finding. The requirement is a floor (>=) and there is no lockfile, so the scanner will reopen this each time upstream releases a new version. A maintainer may want to decide whether the docs site should use an exact pin or a lockfile.
