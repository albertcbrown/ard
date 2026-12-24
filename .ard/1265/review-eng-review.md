---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/initcmd/upgrade.go"
    line: 114
    severity: medium
    message: |
      Plan and Propose skip the permission pre-check that `ard init --pr` runs (the worker's report says so). A missing token scope then surfaces late, as a push or PR error, instead of an upfront message.
      Run the same check in prepareUpgrade, or note the difference in the plan and docs.
  - file: "internal/servecmd/starterupdate.go"
    line: 100
    severity: medium
    message: |
      plan.md's test plan names a test that the status comment is posted once per drift set, and none exists (claimComment and the dry-run skip are untested).
      Add a test that confirms twice with the same SHA and expects one CreateComment.
  - file: "internal/initcmd/upgrade.go"
    line: 131
    severity: low
    message: |
      The "PR creation fails after the push" edge case in plan.md has no test. The error text naming the branch is good; pin it with a failing fake CreatePR.
---
The change follows plan.md: shared `prepare`, `Plan` and `Propose`, the `starter_update` key, the notice, the confirm flow and the docs. Tests pass. The gaps are a skipped permission pre-check and two plan test cases that were not written, and none of them blocks.

## Checks
- Lint: `make lint` not run (the full build was slow in this environment). `go build` and `go vet` did not report errors in the changed packages.
- Tests: `go test ./internal/initcmd ./internal/servecmd ./internal/keymap ./internal/ui ./internal/snapshot` all pass.
- Diff coverage: not measured. I compared the test names with plan.md's test plan, and the gaps are in the findings.
