---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is a docs-only refresh of the docs site landing page and the README: the label table, the loop list and a link to the command center. Every claim has to be checked against the code before it is written. The only triage role in this repository is the engineer, and that role is enough for a change this size.

## Routing
- triage:engineer: check each item in the audit against the code (the label definitions and the loops that serve.go starts), then list the exact edits to docs/site/index.md and README.md.
- worker engineer: make the documentation edits and record in the PR any audit item the code contradicts.

## Open issues
- Open issues #953 and #954 also edit docs/site/labels.md and mkdocs.yml and cover the waiting label and the command center. This change should link to those pages and stay consistent with them rather than duplicate them, so expect small merge conflicts if they land first.
- The loop count in serve.go may change while #972 (mirror write-through) is open. The README should avoid a hard-coded loop count where it can.
