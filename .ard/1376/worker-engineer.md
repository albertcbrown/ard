---
role: engineer
status: done
attempt: 1
---
Trims the embedded starter prompts for the engineer worker, engineer triage and the four reviewers, removing report-format rules that close-out's parser already rejects with a clear error. This cuts per-job input tokens without changing what the roles may do.

## Changes
- workers/engineer, triage/engineer, reviewers/eng-review, reviewers/product-manager-review: now exactly 200 lines (from 213 to 319). Format rules, per-key restatements and repeated key bans are gone. Each keeps one example per outcome.
- reviewers/license-review (315 to 230) and reviewers/security-review (341 to 260): same trim; their tool, dependency and allowlist sections are kept.
- Kept verbatim: Trust and injection rules, the steering-text-is-high-blocking rule, Repo context sections (restored verbatim from the earlier version), write allowlists, git/gh/env bans, needs-human cases, network rules, secret-handling rules, and the reviewers' last-action sentence.
- Review round: restored the eng-review missing-test blocking rule, the "what would someone relying on this change implement or test wrongly" question, and the Lint fallback sentence.
- Tests: example-block minimums lowered from 4/5 to 3/4 in worker, pm and license tests, because examples were merged. Dropped pinned phrases only for deleted format text. `TestStarterPromptLength` in roles_test.go now enforces 200 lines, with explicit ceilings for the two exceptions.

## Testing
`gofmt -l internal/roles/*.go` is clean. `go test -short ./internal/roles/` passes (about 145s). All example-parsing and contract-trap tests pass unchanged. I did not run `make lint` (it timed out in the earlier round).

## Review findings
- internal/roles/roles_test.go:351 (blocking, 345-line ceiling): partly fixed. Ceiling is now 200. Worker, triage/engineer, eng-review and pm-review are at 200. license-review (230) and security-review (260) are not: the remaining text is tool, dependency, secret-handling and Repo context rules that nothing enforces and the plan says to keep. They have explicit per-file ceilings in the test.
- eng-review prompt (medium): fixed. The missing-test rule, the relying-on-this question and the Lint fallback sentence are restored.
- product-manager-review prompt (low): fixed. The needs-human example for a diff with no change outside .ard/ is back.
- triage/engineer (info): no audit table was produced; deletions were format rules rejected by Parse or restated elsewhere.

## Open issues
- license-review and security-review exceed the plan's 200-line target. Getting them there means dropping guidance no close-out check enforces. A maintainer should either accept the ceilings or amend the plan.
- Because Repo context is kept verbatim, the examples in several prompts were shortened.
