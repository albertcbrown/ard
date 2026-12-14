---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds five bullets to `docs/site/security.md`. Each claim I checked against the code and the existing docs holds. Approved.

## Checks
- Lint: no repository lint entry point applies to a docs-only change, and I did not run mkdocs. I checked by hand that the three link anchors exist: `configuration.md#environment-variables`, `workers.md#network` and `workers.md#recording-fetched-files`.
- Diff coverage: skipped; the change adds no code.
- Claims checked against the code:
  - The host reach list matches `HostReach()` in `internal/executor/local/hostwarn.go`.
  - The WARNING text matches `internal/ui/config.go`.
  - `.ard/config.local.yaml` is rejected in `internal/committer/codepath.go` and `internal/worker/unit_test.go`, is never put in snapshots (`internal/configsrc/configsrc.go`), and is added to `.gitignore` by `internal/initcmd/gitignore.go`.
  - The `none (unverified)` text comes from `internal/worker/pr.go`.
  - The `ARD_AGENT_IMAGE` text matches `docs/site/configuration.md`.
  - The `network` advisory text matches `docs/site/roles/workers.md`.
  - The reviewer aid's no-network-under-Docker behaviour matches `docs/site/roles/reviewers.md`.
