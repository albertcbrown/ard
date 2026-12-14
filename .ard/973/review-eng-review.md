---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/servecmd/dispatch.go"
    line: 87
    severity: medium
    blocking: true
    message: |
      A waiting issue with no stored blocked-by edges is treated as "all blockers closed" and released.
      The poller's readBlockers only logs `mirror.blocked_by_failed` on a read error and leaves the edges empty, so one transient BlockedBy failure (or a not-yet-read issue) makes ApprovalWatch.Tick (internal/controller/approvals.go) call Release, removing ard:approved and the engineer `:done` and forcing a re-plan. The old code re-read blockers live, so an error aborted the tick instead.
      Fix: have waitingFromMirror skip (or mark unknown) a waiting issue whose edges were never successfully read, e.g. track "edges known" per item, or treat zero edges on an ard:waiting issue as unknown. Add a test with a waiting issue that has no edges.
  - file: "internal/controller/approvals.go"
    line: 98
    severity: low
    message: |
      The watch keeps releasing (a write to GitHub) while the mirror is stale, since it reports Claims() == false and only checks the kill switch. The release then rests on data that may be older than 90 s. Consider skipping Release while stale, or accept it as documented (the proposal says the approvals loop continues).
  - file: "internal/servecmd/dispatch.go"
    line: 87
    severity: info
    message: |
      A cross-repository blocker's state comes from the edge as last read, so its close is seen only at the next blocked-by read or the 30 min resync. Previously the per-minute sweep saw it. The proposal text only promises in-repo blockers, so this is a known gap rather than a bug.
  - file: "internal/snapshot/open.go"
    line: 84
    severity: low
    message: |
      MirrorStale is computed from OpenAsOf with no start-up grace, while the controller's Staleness counts from process start. The dashboard's "claims paused" can disagree with the real pause just after start. The import is also placed between "fmt" and "sort" in the stdlib block; goimports grouping would put it with the module imports.
---
The change delivers the events, the dispatcher, the stale pause and the mirror-backed approvals watch, and its tests pass. It needs changes because a waiting issue whose blocked-by edges are empty (for example after a failed read) is released as if every blocker had closed.

## Checks
- Lint: `make lint` runs `go vet ./...` and `gofmt -l .`. I ran `gofmt -l internal/` instead, which flagged only a pre-existing testdata file. I did not run `go vet`.
- `go build ./...` succeeds.
- Tests with coverage: `go test -cover` on mirror (90.8%), controller (93.4%), servecmd (83.3%), snapshot (92.6%) and ui (94.2%) all pass. I did not write a per-line profile, and found no untested core path beyond the empty-edges case in the finding.
