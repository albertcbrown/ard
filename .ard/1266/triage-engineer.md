---
role: engineer
status: done
attempt: 1
---
Plans a docs-only update to the operations, command center, keys and troubleshooting pages, with every drift state, message and key checked against the shipped starter drift and command center code. Size M, risk low.

## Open issues
- Open issue 1269 also edits the operations page, so the worker should keep its edits to the Upgrades section to limit merge conflicts.
- `make docs-check` needs mkdocs-material installed; without it only the docscheck Go test can run.
- `binary_older` is not a per-file state in the code but a whole-check result; the plan documents it that way.
