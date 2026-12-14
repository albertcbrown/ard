---
role: engineer
status: done
attempt: 1
---
Refreshes the plan against main: a decorator around the live effects applies each accepted label, state and blocker change to the mirror, the mirror ignores polls with the same or older `updated_at`, dry-run is left untouched, and a hook is left for part 4. Size S to M, risk low to medium because the changed upsert rule affects every poll.

## Open issues
- GitHub writer methods return no `updated_at`, so the mirror keeps the old value and the next delta poll reconciles.
- The decorator is wired where `serve.go` builds the wiring, since the mirror is created after the effects are opened.
- The architecture test under `internal/effects/archtest` may restrict the new import of the mirror package; the worker should check it.
- Other open issues may also edit `docs/proposal.md`, so merge conflicts are possible.
