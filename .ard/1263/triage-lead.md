---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is a docs-only fix to the install page: put building from source first, mark the Homebrew path as not yet available, add the optional host tools to the requirements, and link the Guardrails reference. It touches one Markdown page and no code, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm which host tools are needed and when, list the edits to docs/site/install.md, and plan the make docs-check run.
- worker engineer: edit the documentation and run the docs check.

## Open issues
- The issue does not ask to change the release workflow or the Homebrew tap. That work stays with the existing Homebrew delivery issue (177), and changes under .github/ need a human.
- Issue 1261 also fixes factual errors in nearby docs pages, including getting-started. The two may overlap a little, so whichever lands second may need a small rebase.
