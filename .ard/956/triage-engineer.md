---
role: engineer
status: done
attempt: 1
---
Updates the docs landing page label table and command center link, and rewrites the README loop table without a hard-coded loop count. Each audit claim was checked against the code. Size S, risk low.

## Open issues
- The audit calls the issue-list loop "issues", but the code names it `mirror`. The plan uses `mirror` and fixes the same word in the `--loops` list in docs/site/operations.md, a one-word edit outside the two named files.
- Two other open docs issues edit docs/site/labels.md and mkdocs.yml, so this change avoids those files to limit conflicts.
