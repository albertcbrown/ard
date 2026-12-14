---
role: engineer
status: done
attempt: 1
---
Adds an in-memory override of today's repo daily spend cap. With Budget & limits focused on the dashboard, `]` raises and `[` lowers it by $10. The claim gate, the budget notice and the snapshot all read the effective cap, and a change wakes the loops.

## Changes
- internal/budget/override.go (new): `Override` with Step, Effective and Active. It clears when the configured cap changes or at display-zone midnight. It logs `budget.override from= to= cfg= reason=key|config_changed|midnight`. Bounds: $10 to 2× the configured cap.
- internal/budget/budget.go: `Denied` and `Capped` use the effective cap; adds `SetOverride` and `EffectiveRepoCap`.
- internal/servecmd: `budgetOvr` on wiring wired into the gate; `BudgetUp` and `BudgetDown` controls with toasts and a loop wake; the snapshot gets a `BudgetCap` source.
- internal/snapshot: `SpendView.RepoCap` is now the effective cap, plus `RepoCapConfig` and `RepoCapOverride`; the config view gets budget fields.
- internal/keymap, docs/site/configuration.md: `budget_up` (`]`) and `budget_down` (`[`) dashboard actions.
- internal/ui: `Controls` gains BudgetUp and BudgetDown. The keys act only with `boxLimits` focused; elsewhere a toast says to focus it. The footer hint, `?` help, the box (`override, config $50`) and a new config-screen `budget_usd_per_day` row show the override.
- docs/proposal.md: budget bullet, config comment and dashboard bullet.
- Goldens: dashboard help, focus footer and the remap helps.

## Testing
Ran `go test ./internal/...` and `go vet` on the changed packages; all pass. Added override tests (raise, lower, ceiling, floor, clear on config change, clear at midnight, one event per change, gate use), servecmd control tests, a UI key test (focused and unfocused) and a render test of the override mark. Goldens regenerated with `-update`. I did not run `make lint`.

## Open issues
- The plan's floor, "spend rounded down to $10", could give $0, which means no cap. The floor is a plain $10 instead (a lower cap than today's spend only stops new jobs). A maintainer should confirm.
- The plan's two choices, a 2× ceiling and a clear at local midnight, are implemented as written and need maintainer confirmation.
- There is no dry-run-specific code: the controls make no GitHub effects, so dry-run behaves the same. It has no dedicated test.
- No new golden covers the override box at the three sizes; one assertion test covers it.
