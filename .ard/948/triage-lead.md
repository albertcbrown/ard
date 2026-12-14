---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is a docs-only change to the operator configuration page: fix the stale statements, put a misplaced paragraph back in its section, and add the missing keys and environment variables, checking each against the code. Only the engineer triage role exists here, and it can plan the claim-by-claim check, so the plan needs only that role. The engineer worker then edits the page.

## Routing
- triage:engineer: check each listed claim against `internal/config/`, `internal/budget/` and `docs/proposal.md`, and write the edit steps for `docs/site/configuration.md`, plus `mkdocs.yml` if a page is added.
- worker engineer: Markdown edits to the configuration page. No code changes.

## Open issues
- Issues 907 and 872 also plan edits to `docs/site/configuration.md`, so merge conflicts are likely. Neither has merged, so the Keyboard link to a keys reference page and anything about `ard config keys` should stay out until 872 lands.
- The list in the issue comes from an audit nobody has checked yet. Where the code disagrees, the PR should follow the code and say so.
