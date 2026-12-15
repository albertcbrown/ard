---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner flagged two test helpers in internal/agent/claude as unused. Both are actually called from test files that appear to sit behind build tags (cli_integration_test.go and capture_test.go), so the default lint build never sees those callers. The fix is narrow and test-only, so only the engineer needs to plan it.

## Routing
- triage:engineer: choose the fix. The options are to move each helper into the build-tagged file that calls it, give the helper the same build constraint, or add a justified lint suppression. The plan should also check that `make lint test` passes both with and without the tags.
- worker engineer: test-only code change in one package.

## Open issues
- Deleting the helpers would break the tagged integration and capture tests, so the plan must keep them.
- Issue 1140 also touches internal/agent/claude, but different files (parse.go, parse_test.go), so the two should not conflict.
