---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds the eight troubleshooting entries the issue asks for, in the existing page style, and touches only `docs/site/troubleshooting.md`. The messages and lock behaviour I spot-checked match the code, so I approve. I did not check every claim.

## Checks
- Lint: no lint run; the change is Markdown only and adds no code.
- Diff coverage: skipped; the change adds no code lines.
- Verified in the code: the error and notice strings (`holds the leader lock`, `holder unknown`, `no redacted copy yet`, `withheld: not redacted`, `could not open the browser`, `unknown action`, `is bound to both`, the keyboard-only local config). The lock path, which dry-run and live runs share, also matches.
- Linked targets exist: `labels.md#blocked-by`, `keys.md`, `operations.md`, `security.md`, `command-center.md` and `command-center/issue-and-job-pages.md`.
- Not verified against code: the 50-entry limit on `fetched:`, the single automatic retry, and the exact `pending · budget` and `pending · limit` wording.
