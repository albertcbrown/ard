---
role: engineer
status: done
attempt: 1
---
Raises the pymdown-extensions lower bound in the docs site requirements file to 14.1, the latest PyPI release, which the pinned mkdocs-material accepts. Size S, risk low; the check is a strict docs build.

## Open issues
- The requirement is a floor with no lockfile, so the scanner will reopen this on every upstream release. A maintainer may want to decide on an exact pin or a lockfile.
- Issues touching the same requirements file may need a rebase.
