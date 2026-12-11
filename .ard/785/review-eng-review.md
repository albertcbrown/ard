---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/worker/guard.go"
    line: 163
    severity: info
    message: |
      The worker prompt line the issue asked for is not added. plan.md step 5 omits it on purpose, because .ard/workers/ is human-owned and rejected by CheckCodePath. A maintainer still has to add "Do not leave backup files. On macOS use `sed -i ''`, or avoid in-place sed." by hand.
---
The change adds a base-name backup check after the Deleted early return, so deletions stay allowed. It covers the cases plan.md and the issue name, and the docs are updated. Approved.

## Checks
- `go test ./internal/worker -run TestCheck`: passes.
- Lint: `make lint` printed only `internal/roles/testdata/docs/skips/src/_x.go:3:8: expected ')', found 'EOF'`. That file is a testdata fixture the change did not touch, so I ignored it. Nothing was reported on the changed files.
- Diff coverage: `backupName` and the new `checkOne` branch are both executed by `TestCheckBackupNames`. That test covers rejected paths, deleted paths, near-misses, nested paths and a `.bak` directory.
