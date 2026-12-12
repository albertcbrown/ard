---
role: engineer
status: done
attempt: 1
---
ard now suggests and sets GitHub "Blocked by" links itself. The triage engineer can list `blocked_by` entries, and after its close-out the controller adds file-overlap and migration links, avoids cycles, posts one comment per issue and remembers links a person removed.

## Changes
- `internal/closeout`: `blocked_by` parsed and validated (unknown kind, non-positive or non-integer issue dropped with a log line; max 5; `why` cleaned and capped; non-list is malformed; triage engineer only). Carried in `Plan`. New optional `Deps.Dependencies` hook, run after a done triage-engineer close-out.
- `internal/deps` (new): `Plan` (model suggestions, overlap, migration, direction rule, cap, removed pairs), `WouldCycle`, `Apply` (effects, dry-run logs only, one comment per changed set), `Sync` (removal detection), `Runner` (gathers open issues, plans from main, live blockers).
- `internal/github`, `internal/github/fake`, `internal/effects`: `AddBlockedBy` (POST with the blocker's numeric id, so `Issue.ID` is new), fake `RemoveBlockedBy` helper, Live and DryRun.
- `internal/state`: migration 0010 (`issue_deps`, `dep_comments`), `dependencies.go`, schema golden.
- `internal/agentjob`, `internal/triage`, `internal/servecmd`: untrusted `.ard-input/<n>/open-issues.md` for triage jobs (50 issues, 20 files each); wiring of the hook and the input.
- Starter prompts (`internal/roles/triage/engineer`, `lead`) and `docs/proposal.md`, `docs/layout.md`.

## Testing
`make lint test`: all pass (go vet prints a pre-existing parse note for a testdata file). New tests: rolefile parsing, `deps` table tests for each kind, direction, cap, cycles, removed link, dry-run, one comment, file extraction, HTTP POST body, state, open-issues file, dry-run effect, prompt assertions. An earlier run failed on the label-literal rule and a test cap miscount; both fixed.

## Open issues
- Human step: copy the starter prompt changes into the protected live prompts `.ard/triage/engineer/prompt.txt` and `.ard/triage/lead/prompt.txt` in a separate PR.
- The Writer has no comment update, so a changed link set posts a new full-list comment instead of editing the old one.
- Removal detection compares ard's recorded links with the live list at each later close-out; GitHub does not say who removed a link.
- Cycle search is a small walk in `internal/deps`, not an extraction of `internal/triage/deps.go`.
- Not covered by tests: the close-out hook wiring and the servecmd Runner glue; `AddBlockedBy` HTTP uses the numeric id lookup as planned but was not checked against the live API.
- Candidates' links are read from GitHub per run (up to 51 calls).
