---
role: engineer
status: done
attempt: 1
---
The triage engineer's role file can now carry `size`, `risk` and `areas`, and a new `triage.needs_human` config makes the fan-in gate escalate matching plans to `ard:needs-human`. The check runs before any approval ask or worker start, whatever `require_approval` is, and fails closed when values are missing.

## Changes
- `internal/triagelevel/` (new leaf package): size, risk and area vocabulary, ranking and the escalation reasons, shared by closeout, config, triage and digest. Listed in `docs/layout.md`.
- `internal/closeout`: `size`, `risk` and `areas` parsed and validated like `inputs:` (unknown value is malformed, duplicates dropped, at most 10 areas, triage:engineer only). They are carried from the redacted role file into `Plan`; new `TriageOf` returns the newest engineer assessment and job ID.
- `internal/config`: `triage.needs_human.{min_size,min_risk,areas}` in raw parsing, validation, `Resolved.TriageNeedsHuman`, `Keys()` and render. Unknown keys and values are rejected.
- `internal/triage/escalate.go` (new): pure `decideEscalation` and `gateEscalate`, called from `gateIssue` (and in the dry-run branch, where it only logs `triage.would_escalate`). It posts one comment naming the rule only, adds the label and records a gate event with reason `size`, `risk`, `area` or `no-size-risk`. A same-job, same-values release is not escalated again; a new engineer job is re-checked.
- `internal/digest`: counts open issues held by each rule.
- `internal/roles/triage/engineer/prompt.txt` and `internal/roles/config.yaml`: starter prompt asks for the fields; commented config example. Nothing under `.ard/` was touched.
- Docs: `docs/proposal.md`, `docs/site/configuration.md`, `docs/site/roles/triage.md`, `docs/site/labels.md`.

## Testing
`make lint test`: everything passed except `internal/roles` `TestEngineerContractTraps/extra_key`, which used `size: M` as its example of an unknown key. I changed it to `effort: M` and reran the `TestEngineer*` tests, which pass. `go vet` prints a parse error for the existing fixture `internal/roles/testdata/docs/skips/src/_x.go`; it does not come from this change. Added tests: `closeout/assess_test.go`, config load cases, `triage/escalate_test.go` (table for the pure decision and for the gate: each rule, `require_approval` on and off, missing values, no rules, release, new job, dry-run), a digest counter test and a starterdrift case.

## Open issues
- `internal/controller/status.go` exists but has no gate-reason counts today, so the status counts from the issue were not added; only the digest counts them.
- The gate's `fHuman` reasons (no worker, unknown role) take precedence over escalation, and the escalation runs after the plan-exists check.
- The owner must refresh `.ard/triage/engineer/` with `ard init` after merge; until then the repo's own engineer prompt omits the fields, so with rules set every plan ends `no-size-risk`.
