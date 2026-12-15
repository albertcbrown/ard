---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lts scanner reports that the certifi floor in the docs site requirements is one release behind the latest. This is a narrow dependency bump in a single requirements file with no code or API impact, so only the engineer plans it.

## Routing
- triage:engineer: confirm the new release, decide whether to raise the >= floor, and set the check (for example a docs site build).
- worker engineer: edit docs/site/requirements.txt; the role has network access to verify the release on PyPI.

## Open issues
- The requirement is already an open lower bound, so a fresh install picks up the new release without a change. Raising the floor only matters if the project wants it to track the latest release. A maintainer may prefer to close the issue instead.
- Sibling lts issues for the same file (idna, pymdown-extensions) touch the same lines region; merging them one after another may cause small conflicts.
