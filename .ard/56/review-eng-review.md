---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/agentjob/command_test.go"
    line: 796
    severity: high
    blocking: true
    message: |
      The core of the Docker-only enforcement is untested in its positive direction. TestExecJobRequireContainer only checks that a host-capable adapter leaves RequireContainer false.
      No test shows that ExecJob sets RequireContainer for a DockerOnly adapter, nor that worker/run.go:395 does. If either line were deleted, every test would still pass and kimi would run on the host.
      Add a case with a DockerOnly fake adapter (and a worker execJob case). plan.md also lists a local Prepare case "with an agent image it succeeds" (RequireContainer set, ARD_AGENT_IMAGE set); local_test.go only tests the failure.
  - file: "internal/servecmd/cfgloader_test.go"
    line: 1382
    severity: medium
    message: |
      TestLoadRejectsKimiWithoutContainer never calls cfgLoader.Load. It calls res.HostForbiddenErr directly, so the wiring in cfgloader.go:61 (and the dockerOnly field set in serve.go) is not exercised. Deleting that block would not fail any test. Drive Load with a fake source, as the neighbouring tests do.
  - file: "internal/servecmd/serve.go"
    line: 684
    severity: medium
    message: |
      On executor k8s, KIMI_API_KEY is not in AllowEnv (only the two claude names), and HostForbidden returns nothing for k8s. A kimi role therefore passes config check and Load, and each of its jobs then fails at Start with a forbidden-env error.
      The docs say the chart list must be extended first. Fail early instead: reject kimi roles on k8s in HostForbiddenErr or the config check until the credential is forwarded.
  - file: "internal/scanner/engine_agent.go"
    line: 204
    severity: low
    message: |
      Usage-limit classification (also servecmd/reaping.go:113 and observe.go:19) is hard-wired to Creds.For("claude").Auth. That is harmless today because kimi never sets LimitHit, but it will misclassify the first adapter that does. Consider keying by the role's adapter.
  - file: "internal/agent/kimi/testdata/CAPTURE.md"
    severity: info
    message: |
      The fixtures are synthetic and named synthetic_*, as the plan allows. Replace them with a scrubbed real capture when one is available.
---
The Docker-only design and per-adapter credentials follow plan.md and the targeted tests pass. The positive RequireContainer path (ExecJob and worker execJob) and the plan's Prepare-with-image case have no tests, so this needs changes.

## Checks
- Lint: `make lint` fails on `internal/roles/testdata/docs/skips/src/_x.go` (parse error in a fixture the change did not touch). I also ran `go vet` on the changed packages (agent, agentjob, config, modelauth, servecmd), which is clean.
- Diff coverage: `go test -cover` gives kimi 93.9%, agentjob 90.1% and modelauth 89.6%, all passing. The untested lines are the `RequireContainer = true` branches named in the findings.
- Not run: the full suite. Checksum and fetched-file checks do not apply, since the change fetches no files.
