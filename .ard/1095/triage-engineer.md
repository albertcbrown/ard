---
role: engineer
status: done
attempt: 1
---
Raises the certifi lower bound in the docs site requirements file to the latest release, a one-line change. The release exists on PyPI. Size S, risk low.

## Open issues
- The requirement is an open lower bound, so fresh installs already get the newest release; raising the floor is optional and a maintainer may prefer to close the issue.
- The sibling idna and pymdown-extensions bumps have already landed on main, so the file is current and no conflict is expected.
