---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "docs/site/kubernetes.md"
    line: 1
    severity: info
    message: |
      The strict mkdocs build could not be run here because mkdocs is not installed. The relative links and the new nav entry look correct by inspection, but run `make docs-check` in CI to confirm.
---
The new page matches the code I checked: the `--k8s-*` flags and their `ARD_K8S_*` variables, defaults, digest-pinning and builder-settings rules, the `roles_repo` restriction, the `evicted` cause and the "executor changed" restart error. It also has a nav entry and cross-links, and touches no code or protected paths. Approved.

## Checks
- Lint/docs build: `make docs-check` needs mkdocs, which is not installed, so the strict site build was skipped.
- `go test ./internal/docscheck/...` passes.
- Diff coverage: skipped; the change is docs only.
- Claims checked against `internal/cli/cmd_serve.go`, `internal/servecmd/serve.go`, `internal/config/defaults.go`, `internal/reaper/finish.go` and `deploy/charts/ard-serve/values.yaml`.
- Not checked: the chart value descriptions beyond the values.yaml keys, and the Helm render-time refusal rules for a live install.
