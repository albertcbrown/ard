---
role: engineer
status: done
attempt: 1
---
Plans a docs-only edit of steps 2, 6 and 7 of the getting-started page, with each claim checked against the init, serve and command-center code and against the labels page. Size S, risk low.

## Open issues
- The audit is partly wrong: context docs and the `.gitignore` line are added only when missing, the command center opens only in a terminal (or with `--ui`), and `ard:waiting` is set after planning, not when the issue is filed. The plan follows the code; the PR should say so.
- Step 6 already links the command center, and the labels page already exists, so no `mkdocs.yml` change is needed.
