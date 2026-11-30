---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Lets scanner-stage jobs run on the Kubernetes executor. Their pods get a writable output directory and the findings file comes back with the job result, while /work stays read-only. The change spans the kube executor, the pod contract, the jobs admission chart and the proposal. Only the engineer triage role exists here, so the engineer plans it and the engineer worker implements it.

## Routing
- triage:engineer: plan the emptyDir output mount at the ARD_OUT path, how the post container returns out/ to the controller, matching updates to internal/jobpod and the jobs admission policy, the proposal update, and the tests (unit and kind e2e) that prove the agent cannot write /work.
- worker engineer: code, chart and doc change with tests.

## Open issues
- The dependency appears to have landed: the Kubernetes executor already refuses jobs that set Job.Output (internal/executor/kube/kube.go:170), which is the change this issue builds on.
- The admission policy lives under deploy/charts/ard-serve/, a protected path in .ard/config.yaml. The pull request will wait for a human approval before merge.
- No architect, product-manager or documentation-planner role exists. The pod and admission contract change would normally get architect review, so a maintainer may want to check that part of the plan.
