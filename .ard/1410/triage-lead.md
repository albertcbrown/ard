---
role: lead
status: done
attempt: 1
next: [triage:engineer, triage:architect, triage:product-manager, triage:designer, triage:documentation-planner]
worker: engineer
---
Stage one of the needs-human reports split: the starter worker, triage and reviewer prompts gain four fixed report headings, and close-out parses them so the needs-human comment leads with the decision line, falling back to today's text when the headings are missing. The change sets a contract between the starter prompts in internal/roles and the parser in internal/closeout that later stages build on, and it changes a comment maintainers read, so the plan needs requirements, the comment's layout and the docs before the engineer writes the steps.

## Routing
- triage:engineer: implementation steps in internal/roles and internal/closeout (comment.go, with redaction, the character cap and neutralisation), the fallback path and the test plan.
- triage:architect: the heading format is a cross-package contract between prompts and close-out, and stages 2 to 5 store and reuse it, so the parse rules and the fallback should be settled once.
- triage:product-manager: user-visible change to the needs-human comment; acceptance should match the parent design in #1375 for this stage only.
- triage:designer: order, wording and layout of the needs-human comment and of the four headings in the prompts.
- triage:documentation-planner: the proposal's close-out section and the docs site pages that describe needs-human comments and role reports.
- worker engineer: Go change with unit tests plus prompt and docs edits.

## Open issues
- Ordering: this stage overlaps #1376 (starter prompt trim), which is still open and touches the same starter prompts and internal/closeout. The issue says to land after #1376 or rebase onto it, so it is not blocked, but the engineer should suggest the dependency link.
- #1405 and #1406 also plan edits in internal/closeout and docs/proposal.md; expect merge conflicts if they land at the same time.
- The prompts changed here are the starter copies under internal/roles, not the owner-maintained role directories under .ard/; the dogfooding copies under .ard/ change only through a human-merged pull request or a starter update.
