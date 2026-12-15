---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change applies De Morgan's law to one test expression, as the issue asks. The rewrite is logically equivalent to the original. Approved.

## Checks
- Test: `go test ./internal/config -run TestNetworkDefaultAndOverride` passes.
- Lint: not run; I only checked the equivalence by hand.
- Diff coverage: the changed line sits inside an existing test that runs it.
