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
The backup-name check sits after the Deleted early return, so deletions stay allowed. It matches plan.md and the issue, and the docs are updated. Approved.

## Checks
- `go test ./internal/worker`: passes.
- Lint: not re-run this round. Last round `make lint` reported only a testdata fixture the change did not touch, and the change is the same.
- Diff coverage: `TestCheckBackupNames` executes `backupName` and the new `checkOne` branch. It covers rejected, deleted, near-miss, nested and `.bak`-directory paths.

## Previous findings
- internal/worker/guard.go (info, prompt line not added): still present. It is intentional and needs no action from the worker.
