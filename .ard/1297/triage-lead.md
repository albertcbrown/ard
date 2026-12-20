---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lts scanner reported that the docs site's exact pin of mkdocs-material is one patch release behind. The fix is a one-line, patch-level change to the exact pin in docs/site/requirements.txt, with no API or behaviour change, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm 9.8.3 is the release to pin, that it still works with the pinned mkdocs 1.6.1 and with pymdown-extensions 14.x, and give the docs build check.
- worker engineer: update the pin in docs/site/requirements.txt. This role has network access, so it can check the release and build the site.

## Open issues
- Open issue #1298 (pymdown-extensions) also edits docs/site/requirements.txt. Whichever change merges second may need a rebase.
