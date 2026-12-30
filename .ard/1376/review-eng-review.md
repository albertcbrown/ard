---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/roles/roles_test.go"
    line: 351
    severity: low
    message: |
      license-review (230 lines) and security-review (260 lines) still exceed the plan's 200-line target, and the test hard-codes per-file exceptions for them.
      plan.md says these two keep their tool and dependency sections, so some overage is expected. But the issue's target is under 200 lines. Lower the exceptions as they shrink, or record the accepted sizes in the plan.
---
The prompts are trimmed, the length test now uses the planned 200-line ceiling, and the earlier guidance cuts were restored. Two prompts have explicit higher ceilings; plan.md allows them to keep their tool sections, so this is not blocking.

## Checks
- Lint: not run (`make lint` timed out last round). The change is prompt text and one small test.
- Tests: `go test -short ./internal/roles` passes (about 150s), including `TestStarterPromptLength`.
- Line counts from `wc -l`: eng-review 200, pm-review 200, worker 200, triage/engineer 200, license-review 230, security-review 260.
- Diff coverage: every added line in `TestStarterPromptLength` runs. The failing branch fires only on a prompt over its ceiling.

## Previous findings
- internal/roles/roles_test.go (ceiling above 200): partly resolved. The ceiling is 200, and four prompts meet it. Two use explicit exceptions, reported above as low.
- internal/roles/reviewers/eng-review/prompt.txt (guidance cut): resolved. The missing-test blocking rule, the "relying on this change" question and the Lint fallback sentence are back (lines 89, 105, 120).
- internal/roles/reviewers/product-manager-review/prompt.txt (needs-human example): resolved. The example is back, at line 194.
- internal/roles/triage/engineer/prompt.txt (no audit table): no longer applicable. This was info only, and the deletions are format rules that Parse rejects.
