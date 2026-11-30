---
role: engineer
status: done
attempt: 1
---
Lets scanner-stage (Output) jobs run under the Kubernetes executor: the agent gets the pod's writable `out` emptyDir at `/out` (`ARD_OUT`), `/work` stays read-only, and `findings.jsonl` comes back with the job result into `Handle.OutDir`.

## Changes
- `internal/jobpod/contract.go`: `FindingsName` constant.
- `internal/jobpost/post.go`: the result tar's `out/` root also packs `findings.jsonl`.
- `internal/executor/workspace/outdir.go` (new): exported `MakeOutDir`, moved from the local executor, which now calls it.
- `internal/executor/kube/kube.go`: dropped the Output refusal; `Prepare` creates the out dir and sets `View.Out=/out`.
- `internal/executor/kube/watch.go`: `pull` copies `findings.jsonl` (shared no-follow `copyRegular`; a missing file is not an error) before the swap.
- `internal/servecmd/scanners.go`: k8s now builds the real agent engine (unused mode parameter removed).
- `deploy/charts/ard-serve/templates/jobs-admission.yaml`: comment only (protected path, needs human review). `docs/proposal.md`, `internal/executor/executor.go`, `internal/scanner/engines.go`: docs and comments updated.

## Testing
`go build ./...`, and `go test` for executor, jobpod, jobpost, servecmd and scanner packages: all pass. Added `TestPrepareOutput`, `TestPullCopiesFindings` (with and without findings), `TestMakeOutDir`; updated jobpost entries and the servecmd k8s case (now an `AgentEngine`). I did not run the full `go test ./...` (the runs timed out while dependencies downloaded).

## Open issues
- Not done from the plan: the kind e2e `ScannerOutput` subtest (needs docker, kind, helm), a symlink-entry test for findings, and a dedicated `buildPod` output test; existing pod and chart tests pass unchanged.
- No `pod.go` comment added; no pod volume change was needed.
- The chart is a protected path, so merge needs human approval.
