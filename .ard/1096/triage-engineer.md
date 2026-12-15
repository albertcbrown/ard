---
role: engineer
status: done
attempt: 1
---
Raises the idna lower bound in the docs-site requirements file from 3.15 to 3.22, which PyPI confirms is the latest release, and keeps the existing advisory comment. The plan has one step plus a dry-run install and a docs build check. Size S, risk low.

## Open issues
- Two other open dependency issues (certifi and pymdown-extensions) edit the same file, so their branches may conflict. Landing them one at a time avoids that.
