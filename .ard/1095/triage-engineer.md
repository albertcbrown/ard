---
role: engineer
status: done
attempt: 1
---
Raises the certifi lower bound in the docs site requirements file to the latest release, a one-line change. Size S, risk low.

## Open issues
- The requirement is an open lower bound, so fresh installs already get the newest release; raising the floor is optional and a maintainer may prefer to close the issue.
- Sibling lts issues edit nearby lines in the same file and may cause small merge conflicts.
