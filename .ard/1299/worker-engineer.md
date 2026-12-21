---
role: engineer
status: done
attempt: 1
---
Adds an `approval:` policy (`manual`, `auto`, `off`). In `auto` mode the triage gate starts plans whose size, risk, areas and paths are within limits without `ard:approved`, posts one auto-approved comment and records a gate event. The worker accepts that recorded decision, so the App never adds `ard:approved`.

## Changes
- `internal/config`: `approval.mode` and `approval.auto.{max_size,max_risk,hold_areas}` (parse, defaults, validation, render, keys, golden). `require_approval` stays as an alias, and `RequireApproval` is derived. Setting both is an error. `auto` keys are rejected unless the mode is `auto`.
- `internal/closeout`: optional engineer-only role-file keys `size`, `risk`, `areas`, `paths`, validated, redacted, stored in the plan record. New `PolicyOf` reader.
- `internal/triage/fanin.go`: `autoApprove` (fails closed on missing values, network rounds, held areas, empty paths, protected paths, `.ard/`, `.github/`). `gateReady` posts the comment after the blocker gate, records a `start` gate event with reason `auto-approved` and then adds the worker label. Dry-run logs `triage.would_auto_approve`.
- `internal/worker/candidates.go`: in `auto` mode accepts the newest gate event `auto-approved` unless a triage job was created after it. The admission re-check is unchanged.
- Starter engineer prompt, `ard init` config comment, `docs/proposal.md`, `docs/site/configuration.md`, `docs/site/roles/triage.md`.
- Tests: `internal/config/approval_test.go`, `internal/closeout/policy_test.go`, `internal/triage/autoapprove_test.go`, worker candidate cases, and `internal/roles/engineer_test.go` (the "extra key" trap used `size`, which is now valid, so it uses `color`).

## Testing
Ran `make lint test`. All packages passed except `internal/roles`, where `TestEngineerContractTraps/extra_key` failed because it used `size:` as its unknown key. I fixed it and reran that test, which passes. I did not rerun the full suite afterwards. Lint (`go vet`) printed a parse error for `internal/roles/testdata/docs/skips/src/_x.go`, which is an intentionally broken fixture that my change doesn't touch.

## Open issues
- Plan deviation: no new `state` store method. The worker reads existing `Events` and `CloseoutsOf`, and the decision is ignored when a triage job was created after the event. The auto path records one `start` event with reason `auto-approved` instead of a separate event plus `start`, so the newest gate event is the decision.
- The live `.ard/triage/engineer` prompt is protected and not edited. Until a maintainer copies the starter prompt change, `auto` holds every plan because the keys are missing.
- The digest/status count of auto-approvals (plan step 6) is not added. It is left for the digest issue.
- No test for the open-blocker case: the event and comment come after `blockerGate` in code but are not covered by a test.
- Conflict noted: `.ard/VISION.md` (human approval gate). The feature is opt-in and defaults to `manual`.
- Size, risk and paths are written by an agent that reads untrusted issue text, so they are advisory evidence.
