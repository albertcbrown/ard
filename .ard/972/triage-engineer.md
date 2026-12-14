---
role: engineer
status: done
attempt: 1
---
Adds a decorator around the live effects that applies each accepted label, state and blocker change to the mirror, makes the mirror ignore polls that carry the same or older `updated_at`, wires it in `ard serve` and updates the proposal. Size S to M, risk low to medium because the changed upsert rule affects every poll.

## Open issues
- GitHub writer methods return no `updated_at`, so the mirror keeps the old value and the next delta poll reconciles; the plan says so in code and docs.
- Other open issues also edit `docs/proposal.md`, so merge conflicts are possible.
- The plan leaves the exact place to create the mirror for the decorator to the worker, because `serve.go` builds the mirror after the effects are opened.
