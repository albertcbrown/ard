---
role: engineer
status: done
attempt: 1
---
Makes ard honour GitHub's native "Blocked by" dependencies at the start gate: an approved issue with an open blocker waits under a new `ard:waiting` label, and when every blocker closes as completed the approvals watch re-arms engineer triage and clears the stale approval. This is the core of the plan; the UI and snapshot part is not done (see Open issues).

## Changes
- GitHub client: `Reader.BlockedBy` (raw request to the dependencies endpoint, all pages, error mapping), `IssueRef` gains `StateReason` and `Repo`; fake gets `SetBlockedBy`, `BlockedByCalls` and live blocker state.
- Labels: `ard:waiting` (constant, `Static()`, colour); label count tests and golden updated.
- `internal/triage/deps.go`, `fanin.go`, `loop.go`: `blockerGate` after the approval check. Open blocker: `ard:waiting` plus one comment, no worker label. Not planned or duplicate blocker, or a cycle (bounded walk): `ard:needs-human` with an explanation. Unreadable cross-repo blocker counts as open with one warning. Results cached per tick.
- Approvals watch: a fourth search for `ard:waiting`; when all blockers closed as completed it calls `Release` and wakes triage (`unblocked-deps`).
- `internal/servecmd/release.go`: release effect through the effect layer (remove approval and engineer `:done`, request engineer, comment, remove `ard:waiting` last so a crash is retried).
- Digest: "Waiting on dependencies" line (hidden at zero).
- `docs/proposal.md`: label table, start gate paragraph, approvals watch paragraph.

## Testing
`go test ./...` passes except nothing new failing; `make lint` stops on `internal/roles/testdata/docs/skips/src/_x.go`, a testdata file that does not parse (not touched by this change). New tests: triage table (no blockers, open, all completed, not planned, duplicate, self/2/3 cycles, cross-repo readable/unreadable, second tick writes nothing), per-tick cache, dry-run; approvals watch release table; release effect idempotence; `BlockedBy` HTTP mapping and 404/403; digest line.

## Open issues
- Not done: snapshot and UI status `waiting #741,#745` (Dashboard, view 2, detail page with blocker states). Needs a follow-up.
- The timeline does not expose who added a dependency, so all dependencies are honoured; documented in docs/proposal.md as a gap. No test for non-collaborator actors for that reason.
- No `UpdateComment` exists, so the waiting comment is posted once per distinct set of open blockers rather than edited in place.
- Release is idempotent but the "unblocked" comment may repeat if a crash happens after it and before `ard:waiting` is removed.
- The `clienttest` suite error-mapping table was not extended with `BlockedBy`; the HTTP test covers 404/403.
