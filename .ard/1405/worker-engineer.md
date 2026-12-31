---
role: engineer
status: done
attempt: 1
---
Adds a shared `## Tests` section to `plan.md` (the lead drafts behaviours, the engineer adds file, package and test name), parses and validates it in `internal/triage`, and stops the fan-in gate with reason `bad-tests` when it is invalid, incomplete or duplicated. Docs-only and config-only issues are routed to the engineer alone by a lead prompt rule.

## Changes
- `internal/config/load.go`: `TestsSection` constant; `plan_section: Tests` is rejected.
- `internal/closeout`: `Writable.Sections`; the starter `lead` and `engineer` may write `## Tests` (granted by role name); `checkPlan` checks every owned section; new `PlanSection` and `PlanSectionLines`; `mergeOwnSections` merges only the owned sections the job changed (compared with the base copy in `commit`), so an untouched `## Tests` keeps the `main` copy.
- `internal/triage/tests.go`: `ParseTests`, `Complete`, `CheckPlanTests`, `TestsError` (fixed text plus line number, no plan text).
- `internal/triage` gate and `internal/servecmd`: `Deps.PlanExists` became `PlanText`; the gate runs the check after `no-plan`, before escalation, and posts the `bad-tests` comment with the plan.md line.
- Starter lead and engineer prompts: format block, Tests rules, docs-only routing. The engineer prompt gets a 220-line ceiling in `TestStarterPromptLength`.
- Docs: `docs/proposal.md`, `docs/site/roles/triage.md` (Tests section, docs-only routing, upgrade step), `roles/index.md`, `configuration.md`, `troubleshooting.md`, `getting-started.md`.

## Testing
`make lint test`: all pass. Added `internal/triage/tests_test.go` (parse table, `CheckPlanTests`), a gate test for `bad-tests`, allowlist, `checkPlan` and merge cases in `internal/closeout`, a config load rejection case, and a prompt test for the format block. Updated the e2e meddling agent in `internal/servecmd/triage_e2e_test.go`, because a lead may now create `plan.md`; it writes an unowned section instead.

## Open issues
- The repository's own `.ard/triage/` prompts are not touched; a maintainer must adopt the starters (`ard init --pr`).
- The CRLF and `MaxRoleFileBytes` edge cases from the test plan are covered only by the CRLF parse case.
