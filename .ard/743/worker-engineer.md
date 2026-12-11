---
role: engineer
status: done
attempt: 1
---
Adds page-specific help for view 2 (Issues) through a new `helpFor(view)`, a new footer, plain-word hold prompts drawn over the board, and the `n`, `o` and `a` behaviour from the plan. Other views keep today's help text.

## Changes
- `internal/ui/help.go` (new): `helpFor`/`helpLines`; view 2 groups Move, Look, Change the issue, Choose what you see, Everywhere; other views return the old `helpText` unchanged. `renderHelp` uses it.
- `stages.go`/`keys.go`: `n` wakes the focused column's loop (Intake triage, Work workers, Review reviewers, Merge merger; other columns toast `no loop for this column`); `o` opens the PR on PR cards and toasts success or `could not open the browser: ...` (also in the shared handler); `a` with no plan toasts `#N has no plan waiting for approval`; narrow hint is now `←/→ switch stage`; new `PRURL`.
- `view.go`: new view 2 footer; hold prompts use the new wording (a short form when the long one would not fit the width, so `[y/N]` stays visible) and draw on body line 1 over the stage board; the approval panel still replaces the board.
- `model.go`: toasts `#N marked: needs a person`, `#N cleared: ard can work on it again`, `released #N`, `approved #N; <role> starts on the next workers tick`; dry-run lines are left as they are.
- `docs/proposal.md`: view 2 bullet and the `h`/`H` description.
- Tests: new `help_test.go`; `hold_test.go` updated; goldens regenerated (`stages-*`, `hold-*`) and `stages-help-{80x24,120x40}` added.

## Testing
`go vet ./...` and `go test ./internal/ui ./internal/servecmd` pass. `make lint test` timed out in this sandbox (2 min limit), so the full suite was not run. New tests cover help groups, other views unchanged, key consistency (every listed key has an effect; every letter with an effect is listed), footer at 80/120/160 columns, prompts keeping the board, `n` per column, `o` on PR cards and errors, and `a` with no plan.

## Open issues
- Scope: only view 2 gets page help, as the plan says. Views 1, 3, 4, 5 and the detail and job pages need follow-up issues; the owner should confirm.
- `f`/`F`, `/` and `R` rows and footer hints are not added; #744 and #745 add them (marked in `help.go` and `stagesFooter`).
- Dry-run hold toasts keep the controller's own text.
