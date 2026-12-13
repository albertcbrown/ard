---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/model.go"
    line: 309
    severity: low
    message: |
      The detail-jobs load is started only after a key press. If the detail is ever opened by a non-key message (for example a mouse click), the jobs will not load until the next key. No such path exists today, so no action is needed. Keep it in mind when the later parts of the #897 split add new entry points.
---
The change adds the data the issue asks for: an uncapped `state.IssueJobs`, a `JobSource` method loaded in a `tea.Cmd` on key press, author and PR in the cache, snapshot and `OpenIssue`, and closed-issue facts with an outside-window check. It adds no per-tick GitHub calls and changes no layout. The tests cover the cases the issue lists. Approved.

## Checks
- `go build ./...` succeeds.
- `go test ./internal/ui ./internal/state ./internal/snapshot ./internal/servecmd` passes.
- `make lint` (go vet ./...) stops on `internal/roles/testdata/docs/skips/src/_x.go`, a deliberately broken fixture that this change does not touch. `go vet ./internal/...` on the changed packages reported nothing.
- Diff coverage: I did not run a coverage profile. I read the new functions and each has a test: `IssueJobs` (many, retries and running, none and cancelled), the `jobInfoSource` mapping, author and PR in the cache and in `OpenIssue`, `ClosedIssue` and `OutsideWindow`, and the UI load, stale-message and error paths.
