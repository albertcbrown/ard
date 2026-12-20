---
role: engineer
status: done
attempt: 1
---
Bumps the exact mkdocs-material pin in the docs site requirements from 9.8.2 to 9.8.3, with a compatibility check against the pinned mkdocs and pymdown-extensions and an optional docs build. Size S, risk low.

## Open issues
- Issue #1298 also edits docs/site/requirements.txt, so whichever merges second may need a rebase.
- Not checked: I did not confirm that 9.8.3 exists on PyPI, or that it works with mkdocs 1.6.1. The plan has the worker do that first.
