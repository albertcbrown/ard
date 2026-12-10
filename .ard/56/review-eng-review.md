---
role: eng-review
status: done
attempt: 2
verdict: approve
findings:
  - file: "internal/scanner/engine_agent.go"
    severity: low
    message: |
      Usage-limit classification (also servecmd/reaping.go and observe.go) is still keyed to Creds.For("claude").Auth rather than the role's adapter. Harmless today because kimi never sets LimitHit; revisit when another adapter reports limits.
---
The previous blocking findings are fixed: RequireContainer is now tested for ExecJob and the worker's execJob, and Prepare is tested with an agent image. Load is driven through the config loader, and kimi on k8s is rejected. Approved.

## Checks
- Lint: not re-run. The previous round's `make lint` failed on an untouched testdata fixture. `go vet ./internal/...` was clean.
- Tests: targeted `go test` passes for agent, agent/kimi, agentjob, config, modelauth, servecmd, executor/..., worker and configcmd.
- Diff coverage: not re-measured this round. The tests for the previously uncovered `RequireContainer` branches now exist.

## Previous findings
- internal/agentjob/command_test.go (RequireContainer positive path untested): resolved.
- internal/servecmd/cfgloader_test.go (Load not exercised): resolved. TestLoadRejectsKimiWithoutContainer now calls Load.
- internal/servecmd/serve.go (kimi on k8s): resolved. HostForbiddenErr rejects Docker-only roles on k8s.
- internal/scanner/engine_agent.go (limit classification hard-wired to claude): still present, low and non-blocking.
- internal/agent/kimi/testdata/CAPTURE.md (synthetic fixtures): no longer applicable. It was info only, and the fixtures are still synthetic as the plan allows.
