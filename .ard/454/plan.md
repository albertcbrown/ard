# Plan for #454

## Implementation

### Steps
1. `internal/jobpod/contract.go`: add `FindingsName = "findings.jsonl"` next to `StdoutName`, and set the `jobpod.AgentPaths()` comment/doc so `Out` is documented as `MountOut` for Output jobs. Do NOT put `Out` in `AgentPaths()` (it is only set for Output jobs, see step 3). Reason: the pod side (`internal/jobpost`) must name the file without importing `agentjob`.
2. `internal/jobpost/post.go` (`handler.result`): change the out root to `Files: []string{jobpod.StdoutName, jobpod.FindingsName}`. `tarball.Pack` already skips a missing listed file and packs regular files only, so a non-scanner job is unchanged. The `/work` root stays as it is; `post` mounts `/out` read-only.
3. `internal/executor/workspace` (new file `outdir.go`): export `MakeOutDir(home string) (string, error)` (move the body of `makeOutDir` and `outDirName` from `internal/executor/local/local.go`, 0700 past umask) and make `local.go` call it. Reason: the kube executor needs the same host-side dir.
4. `internal/executor/kube/kube.go` `Prepare`: delete the `j.Output` refusal (line ~170). After `e.o.WS.Prepare` and the `h.View` setup, when `j.Output`: `h.OutDir, err = workspace.MakeOutDir(h.Home)` (on error `WS.Discard` and return, as the manifest-error path does) and set `h.View.Out = jobpod.MountOut`. Update the `Paths` comment in `internal/executor/executor.go` (the "A Kubernetes executor must supply..." note stays for History; add that k8s gives `/out`). `ARD_OUT` then comes from `executor.ArdEnv` (envpolicy.go:40) with no change.
5. `internal/executor/kube/watch.go` `pull`: after the stdout copy and before/after `swap(h)`, if `h.OutDir != ""` call new `copyFindings(filepath.Join(res, jobpod.RootOut, jobpod.FindingsName), filepath.Join(h.OutDir, jobpod.FindingsName))`, same no-follow Lstat/regular-file rules as `copyStdout` (factor a shared helper `copyRegular(src, dst string, mode)`; dst 0600, O_EXCL-free truncate). A missing file is not an error (the scanner then reports "no findings file"). It must run before `swap` so a retried pull re-copies (`pull` removes and recreates `<id>.result` each time, so the copy is idempotent). Ensure `.result` removal and `Cleanup` (`kube.go` ~404-417, which already `RemoveAllWritable(h.Home)`) delete the out dir; no change expected, verify.
6. `internal/executor/kube/pod.go` `buildPod`: no change to volumes. The `out` emptyDir (256Mi, `Resources.Out`) is already mounted rw on the agent and ro on `post`; `/work` is mounted `ReadOnly: h.ReadOnly` on the agent. Add a comment saying scanner jobs rely on this. Confirm 256Mi covers the 16 MiB findings cap (`MaxStreamBytes`) plus stdout; do not change the default.
7. `deploy/charts/ard-serve/templates/jobs-admission.yaml` (protected path): the existing rules already allow the `out` emptyDir and forbid Secret mounts for the agent, so no new CEL is required. Add one rule only if cheap: the agent's `/out` mount must be an emptyDir (already covered by "agent mounts no Secret volume" + "emptyDir or Secret only"). So change only the header comment (mention the scanner output mount) and run the chart tests (`internal/jobpod/chart_test.go`) to prove the real pod still passes. Mark as needs human review (protected path).
8. `internal/servecmd/scanners.go` `scannerEngines`: remove the `mode == "k8s"` case so k8s builds the real `AgentEngine`; update the doc comment. Keep `scanner.ErrExecutorUnsupported`/`Unavailable` and `skipReason` (still used by tests/other paths); delete only the k8s-specific tests in `internal/scanner/pipeline_llm_test.go:60` and `loop_test.go:216` if they reference the removed wiring, else leave them.
9. `docs/proposal.md`: in the Local-executor details paragraph (the "the Kubernetes executor refuses an `Output` job ... (#454)" sentence, line ~313) and in the controller paragraph (~332) and the LLM-scanner paragraph, replace the refusal with: the pod mounts the `out` emptyDir at `/out` rw for the agent (`/work` stays ro for a ReadOnly job), `post` serves `out/stdout` and `out/findings.jsonl`, and the controller copies findings into `Handle.OutDir` (`<home>/out`). Also fix the comment in `internal/scanner/engines.go` if it mentions k8s refusal.

### Network inputs
None.

### Test plan
Command: `go test ./...` (plus `go vet ./...`); kind e2e: `ARD_KIND_E2E=1 go test ./internal/executor/kube/e2e -run TestKind`.
- `TestPrepareOutput` (`internal/executor/kube/kube_test.go`, replaces the refusal case in `TestPrepareRefusals`): Output+ReadOnly scanner job prepares; `h.OutDir` is `<Home>/out`, mode 0700, `h.View.Out == "/out"`, `ARD_OUT=/out` appears in the pod env.
- `TestBuildPodOutput` (`pod_test.go`): ReadOnly job: agent `/work` mount ReadOnly, `/out` mount rw, `post` `/out` ro, no new volume or Secret mount.
- `TestPullCopiesFindings` (`kube_test.go`/`helpers_test.go` fake result server): a tarball with `out/findings.jsonl` ends up at `h.OutDir/findings.jsonl`; no findings entry → no file, job still finishes; a symlink `findings.jsonl` entry is not followed or copied; a non-Output job copies nothing.
- `TestResultPacksFindings` (`internal/jobpost/post_test.go`): `/out` with stdout, findings.jsonl and other.txt packs the first two only; absent findings is fine.
- `internal/executor/workspace` test for `MakeOutDir` (0700, error if it exists); local executor tests keep passing.
- `internal/servecmd` scanner wiring test: mode k8s with a model credential yields an `AgentEngine`, not `Unavailable`.
- `internal/jobpod/chart_test.go`: the built Output pod passes the admission CEL.
- kind e2e (`internal/executor/kube/e2e`, new subtest `ScannerOutput` with stub agent in `testdata/stub-agent.sh` writing `$ARD_OUT/findings.jsonl`): the file reaches the controller, and a write to `/work` by the agent fails (read-only filesystem).
- Failure cases: out dir creation fails → Prepare errors and discards the worktree; oversized findings are rejected by the scanner's own 16 MiB check.

### Risk
Medium. Pod and admission contract (`internal/jobpod`, `internal/jobpost`), an agent-writable file now crosses the result channel (the tar unpacker limits and no-follow copy apply; the scanner's strict decode and guard run on it as before), and the chart under `deploy/charts/` is a protected path, so merge needs human approval. No migrations or concurrency changes.

### Size
M (about 250 changed lines including tests and docs). Files: `internal/jobpod/contract.go`, `internal/jobpost/post.go`, `internal/executor/workspace/outdir.go` (new), `internal/executor/local/local.go`, `internal/executor/kube/kube.go`, `internal/executor/kube/watch.go`, `internal/executor/kube/pod.go` (comment), `internal/executor/executor.go` (comment), `internal/servecmd/scanners.go`, `deploy/charts/ard-serve/templates/jobs-admission.yaml` (comment), `docs/proposal.md`, tests named above and the kind e2e.
