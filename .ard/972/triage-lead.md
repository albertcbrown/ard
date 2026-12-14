---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is part 3 of the mirror series. It wraps the live effects implementation in a decorator that applies each successful label, state or blocker change to the in-memory mirror, and it leaves dry-run untouched. Part 2 (the internal/mirror package and poller) is already on main, so the work can start now. The change is small and touches two packages, so the engineer can plan it alone.

## Routing
- triage:engineer: plan the decorator over internal/effects, the mirror update API and the rule that the newer updated_at wins against later polls. Also plan the tests (success, failure, dry-run, poll ordering, snapshot render), the hook for part 4's change events and the docs/proposal.md update.
- worker engineer: Go code change with unit tests and a design-doc update.

## Open issues
- The parent design already settles the cross-package approach, so no architect role is needed, and this repository has none.
- Issue #909 and issue #946 both also edit docs/proposal.md, so merge conflicts there are possible.
