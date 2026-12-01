---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the live effects type in internal/effects/live.go with no doc comment. Adding comments is a narrow change inside one file. It changes no behaviour or API, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the three doc comments to add, each starting with the method's name, and confirm that `make lint test` still passes.
- worker engineer: add the comments in internal/effects/live.go.

## Open issues
- Several other exported methods on the same type also appear to lack doc comments, because the scanner groups only three findings per issue. The worker should limit its change to these three so the change matches the scanner's fingerprints, unless a maintainer chooses to widen the scope.
