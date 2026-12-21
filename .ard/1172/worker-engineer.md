---
role: engineer
status: done
attempt: 1
---
Triage candidate selection on the tick now reads only the mirror. The claimed job re-reads the issue live and runs the admission gate before any agent work, and drops the claim if the live issue disagrees with the mirror. Unknown blocker edges hold an issue instead of triggering a live read.

## Changes
- `internal/triage/candidates.go`: `consider` becomes `considerMirror`, which makes no Reader call. It applies the open, PR, label, excluded and held checks, the scanner-author shortcut and the local admission read. Candidates have a new `needsGate` field.
- `internal/triage/admit.go` (new): `Loop.admit` re-checks the conditions on the live issue, then runs the moved gate code (judge, decide, gate, refuse, regate) unchanged.
- `internal/triage/run.go`: new `claimTimeout` (1m). Step 0 runs `GetIssue` and `admit`. On a disagreement it logs `triage.claim_dropped` with a reason and returns, so the deferred slot release runs and nothing is written. The live issue feeds the snapshot. The job uses its own `tick`, so it shares no per-tick state.
- `internal/triage/deps.go`: the `BlockedBy` fallback is removed. Unknown edges return `errBlockersUnknown`, which logs `triage.blockers_unknown` and holds the issue. `findCycle` skips closed blockers.
- `loop.go` and `doc.go`: comments only.
- Test support: the fake gets an uncounted `PeekBlockedBy`. `mirrortest.Live` gets optional `Edges` and a `FakeEdges` helper, used by the triage and servecmd harnesses.

## Testing
`go vet ./...` and `gofmt -l` are clean. `go test ./internal/triage/ ./internal/servecmd/ ./internal/mirror/... ./internal/github/...` passes, and `go test -race ./internal/triage/` passes. I did not run the whole `make test` suite in one go.
- New tests (`claim_test.go`, `mirror_test.go`): `TestClaimRereadsLiveInJob`, `TestCandidateSelectionMakesNoReaderCall`, `TestClaimMirrorDisagrees` (label removed, hold, closed), `TestClaimGatesOnLiveBody`, `TestClaimRereadFailures`, `TestBlockersUnknownHolds`, `TestBlockersUnknownOnBlockerHolds`.
- Updated tests: the live-fallback deps tests (now `TestGateBlockersMakeNoLiveCall`), `TestCandidates`, and the permission-error case in `TestLabelModeIntake`. A permission error now shows as `triage.claim_failed` in the job instead of a tick error, and the next tick retries.

## Open issues
- The issue says the owner must see any plan that touches admission before approval. This change moves the gate into the job.
- `admit` runs the full gate on the live issue for every human-authored candidate, not only the lead's. A body edited after the mirror read is therefore judged on its live hash.
- Dry-run lists mirror candidates and no longer runs the gate.
- I added no bounded context around `Executor.Prepare`; I did not check `internal/executor` for a repo-lock wait.
- The fan-in gate still runs on the tick and its remaining live reads are for #1173. It no longer calls `BlockedBy`.
