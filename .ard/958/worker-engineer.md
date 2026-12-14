---
role: engineer
status: done
attempt: 1
---
Corrects the onboarding runbook: documents the real per-day token cap and removes caveats that point at work that has since merged.

## Changes
- docs/runbooks/onboard-repo.md: `tokens_per_day` added to the per-serve limits and the false "no token-cap setting" paragraph replaced, worded like the configuration page, with an example. Dropped "after #302" (`ARD_GITHUB_TOKEN` is implemented), the #54 cluster caveat and the #59 caveat (`roles_repo` is implemented). The roles `ref` text now says branch, tag or commit, because the code does not require a full SHA; pinning is advice only.

## Testing
Docs only. Grepped the runbook for #54, #59 and #302: none left. Did not run `make lint test` or mkdocs; the file is outside the nav.

## Open issues
- The audit was right on the token cap. The cluster caveat is only softened: the proposal's retry text still says parts of #54 arrive later, so the runbook just asks for a dry-run soak first and claims nothing more about live cluster jobs.
