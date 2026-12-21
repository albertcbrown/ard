---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/digest/digest_test.go"
    line: 247
    severity: medium
    blocking: false
    message: |
      Three test plan cases from plan.md are not written: dry-run posts nothing with the new sections, a day boundary in a non-UTC zone, and the check that no extra per-issue GitHub calls are made.
      The loop test uses fakes, not the real state.Store and mirror.New the plan named. The core paths are covered, so this does not block. Add the dry-run and zone cases to TestTickSections.
  - file: "internal/digest/digest.go"
    line: 214
    severity: low
    blocking: false
    message: |
      Waited is computed from the mirror's UpdatedAt. Any comment or bot edit resets it, so the "time since" can under-report. The docs say "since it last changed", which is accurate. Info only: no label-added timestamp is mirrored.
---
The change follows plan.md: it adds the Shipped, Waiting on you and Progress sections, the new state queries, the Mirror dependency and the docs. It handles errors, caps rows at 20 and prints no free text. Approved. The only gaps are some test plan cases, which are non-blocking.

## Checks
- Lint: `make lint` stops at `go vet ./...` on a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a fixture the change did not touch. As a fallback I ran `go vet` on the changed packages (digest, state, servecmd), which was clean, and `go build ./...`, which passed.
- Tests and coverage: `go test -cover ./internal/digest ./internal/state` passes, with 88.6% and 85.9% of statements covered. I did not produce a per-line profile. The new functions `fillSections`, `waitReason`, `PRJobsBetween`, `IssueCost` and the new render paths all have tests. `waitReason`'s `awaiting-approved` branch (worker request label with `RequireApproval`) is not exercised: `controllerEnv()` is not shown to set `RequireApproval`.
- `servecmd` passes a non-nil `*mirror.Mirror`, so there is no typed-nil risk.
