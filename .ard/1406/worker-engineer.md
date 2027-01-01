---
role: engineer
status: done
attempt: 1
---
Adds a configurable worker order (`workers.order`, overridden by a lead `worker:` list) so several workers run in turn on one branch, with one draft PR after the last. Each earlier worker hands off to the next through the existing `ard:worker:<role>` labels. This round adds the tests the review found missing.

## Changes
- `internal/config`, `internal/closeout`, `internal/triage`, `internal/worker`, `internal/ui`: the order, the list form of the lead's `worker:`, the hand-off close-out, the gate and busy-check changes, and the idle-mark fix, as in the plan (unchanged this round).
- `internal/cli/commands.go`: `CommandPaths` initialises cobra's default help flag and command; unchanged this round.
- Docs: `docs/proposal.md` and the docs site pages named in the plan.
- `internal/triage/inputs_test.go`: new gate test, `network: false` on a later role.
- `internal/worker/sequence_test.go`: new tests for the non-final `finishWithPR` path, a conflict round, and an unreadable lead record.

## Testing
Ran `make lint test`; all pass. New tests:
- `TestGateNoNetworkOnLaterRole`: the issue ends needs-human, no worker is requested, and the comment names the offending role.
- `TestNonFinalFinishWithPRNeverOpensPR`: a push followed by a hold hands off nothing and opens no PR. A push with no hold hands off and opens no PR. With no push and no hold there is no result.
- `TestConflictRoundClaimedByFinalRoleOnly`: with both roles requested, the first role does not claim the round and nothing is handed off.
- `TestUnreadableLeadRecord`: the claim stops when `workers.order` is set, and runs as a single worker when it is not.

## Review findings
- `internal/triage/inputs.go:160`: fixed: added the later-role `network: false` gate test.
- `internal/worker/run.go:1224`: fixed: added the non-final `finishWithPR` test.
- `internal/worker/run.go:121`: fixed in part: added the conflict-round claim and lead-read-failure tests. `needs-network` in stage 2 has no new worker test; `TestBuildNetworkBounce` ("branch exists", "pushed") already covers that rule.
- `internal/closeout/plan.go:200`: not changed: non-blocking; the old-record decode is covered.
- `internal/cli/commands.go:17`: not changed: without it `docscheck` fails (`cli.md` references `--help` and `ard help`, which cobra only creates on Execute).
- `docs/proposal.md`: not changed: the reviewer said nothing to do.

## Open issues
- A review-fix round's claim is covered only through the conflict-round path; both use the same `seq` and owner logic.
