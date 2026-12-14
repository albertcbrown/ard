---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "docs/runbooks/onboard-repo.md"
    line: 114
    severity: info
    message: |
      The cluster sentence now says only to soak in dry-run first. This is a safe claim; the worker's report notes the proposal still says parts of #54 arrive later. No action needed.
---
The docs-only change matches plan.md and the code: the token-cap text mirrors the configuration page, and the stale #54, #59 and #302 caveats are gone. Approved.

## Checks
- Lint: skipped; the change is one Markdown file, and the runbook is outside the mkdocs nav.
- Diff coverage: skipped; no code lines were added.
- Claims checked against the code: `tokens_per_day` row and the `overrides` structure in docs/site/configuration.md; `ARD_GITHUB_TOKEN` is used in internal/servecmd/serve.go; `roles_repo` with an unset `ref` fetches the shared repo's HEAD (default branch) in internal/configsrc/configsrc.go:256-261, and SHA checking applies only when `ref` is a SHA, so "branch, tag or commit" is correct.
