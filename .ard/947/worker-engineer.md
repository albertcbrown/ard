---
role: engineer
status: done
attempt: 1
---
Adds an operator page, "Running on Kubernetes", covering `executor: k8s`, the `--k8s-*` flags and `ARD_K8S_*` variables, the `ard-serve` Helm chart values, role images and what is not supported yet. Every claim was read from the serve command, config code and chart.

## Changes
- docs/site/kubernetes.md (new): the page.
- mkdocs.yml: nav entry after Operations.
- docs/site/configuration.md, operations.md, command-center.md: links to the new page; operations.md also gets the `evicted` failure cause row, which was missing from the table.

## Testing
`go test ./internal/docscheck/...` passes. mkdocs is not installed here, so `mkdocs build --strict` was not run; the role-images runbook is linked by absolute URL because it sits outside docs_dir. I checked the other links by hand.

## Open issues
- Where the plan or audit was wrong, the page follows the code: the pod labels are `ard.albertcbrown/issue|stage|role|job`, not `ard/...`. The chart's `ARD_K8S_BUILD_*` names match the Go flags, so there is no mismatch. The chart also sets only a subset of the flags (it never sets `--k8s-git-base`, `--k8s-pre-budget` or `--k8s-result-grace`), so the flag list is complete and the chart is not.
- docs/proposal.md still says roles with a Dockerfile use the agent image until in-cluster builds exist. The chart now supports role image builds (`roleImages.enabled`). The proposal is not edited here.
- `Status.Transient` was not checked; the page does not mention it. `CauseEvicted` is merged, so it is documented as working.
- The "not supported yet" list is only items verified in code: `roles_repo`, `kimi`, personal access tokens, `ARD_AGENT_IMAGE` and the command-center host meters.
