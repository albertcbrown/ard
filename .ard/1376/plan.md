# Plan for #1376

## Implementation

### Steps
Scope: the embedded starter copies only. Never edit this repository's own `.ard/triage|workers|reviewers/` prompts (agents may not; they pick the change up through the starter drift / ard-init PR a human merges). Current sizes: workers/engineer 319, eng-review 330, license-review 344, product-manager-review 328, security-review 368, triage/engineer 224; the other triage prompts are already under 200.

1. Audit table first (worker keeps it in the PR description, not in a file). For each candidate passage in each prompt, name the check in `internal/closeout` that rejects it (`rolefile.go` Parse: first-line `---`, allowed keys only, `role:` must match, `attempt: 1`, `status` values, `verdict` required/forbidden, `findings` keys, `blocking` bool, `line` int >= 1, `MaxFindings`, message length limits, path validation, `next` list of `review:` entries; `plan.go`/`plan_merge.go` for plan sections; `worker.go` and `paths.go` for diff limits and rejected paths; `network.go`/`fetched.go` for fetched entries). Delete a passage only when a check exists AND its error is clear (`ErrMalformed` messages from `malformed(...)`). If the error is not clear or no check exists, keep the passage.
2. `internal/roles/reviewers/{eng-review,license-review,product-manager-review,security-review}/prompt.txt`: remove the long frontmatter-key rules, per-key restatements, finding field limits and the repeated "never write a next key / worker key" lists that Parse rejects. Keep one short schema example per outcome (approve, changes, needs-human). Target under 200 lines each (security-review and license-review keep their tool and dependency sections).
3. `internal/roles/workers/engineer/prompt.txt`: remove the report-format rules Parse enforces; keep one or two examples. Shorten the "What the controller rejects" list to a one-paragraph pointer only where diff guard (`internal/closeout/worker.go`, `paths.go`) rejects with a named reason; keep the protected-paths and secret-shaped-name list in short form since the worker cannot recover after rejection. Under 200 lines.
4. `internal/roles/triage/engineer/prompt.txt`: trim 224 to under 200 the same way. Leave the other triage prompts alone.
5. KEEP verbatim in every prompt: Trust / UNTRUSTED sections, injection handling (incl. the reviewer rule that steering text is a high blocking finding), "What you may do" write allowlists, git/gh/env-var bans, PR-head rule and Repo context sections, the needs-human cases, network rules, security-review "Never copy a secret / Never build, test or run".
6. Update the pinned-phrase lists in `eng_review_test.go`, `security_review_test.go`, `license_review_test.go`, `pm_review_test.go`, `worker_engineer_test.go` (and `triage_roles_test.go`, `network_prompts_test.go`, `context_prompts_test.go` if they fail): remove only phrases that describe deleted format text (e.g. "300 characters", "2,000 characters", "in double quotes", "blocking: true or false", `MaxFindings` sentence, "next key", "worker key" where the key rules were dropped). Keep every phrase for trust, allowlist, git push, needs-human and tool rules. Do not weaken the example-parsing tests (`*PromptExamples`) or the contract-trap tests: they prove close-out rejects what the prompt no longer states.
7. Optionally add one test in `roles_test.go` (new) asserting each starter `prompt.txt` has at most 200 lines, so size does not creep back.
8. Run `make lint test`. Prompts must stay ASCII, contain no `{{`, `${`, `internal/`, `docs/proposal.md`, `go test`, `make test` (existing bad-lists), and pass the secret scan.

### Network inputs
None.

### Test plan
- Existing: `go test ./internal/roles/...` (`TestWorkerEngineerPrompt*`, eng/security/license/pm review prompt and example tests, `TestStarterPromptsContextDocs`, network prompt tests); `*ContractTraps` must still pass unchanged.
- New (optional step 7): `TestStarterPromptLength`: each `*/prompt.txt` under `roles.FS` has <= 200 lines; fails with the file name.
- Failure case: a removed pinned phrase is deliberate; a kept-section phrase disappearing must fail the test.
- Command: `make lint test`.
- Follow-up for a maintainer (not the worker): compare job cost and close-out rejection rate for a week after the starter drift PR merges.

### Risk
Low to medium. Prompt text only, no code or interface changes. Risk is behavioural: a model may drop a rule it relied on and raise rejection rate, hence the per-passage evidence rule. No protected paths touched (not under `.ard/`). #1373 and #1374 have closed and are on main; #1372 is still open and may also edit prompts, so rebase conflicts are possible.

### Size
L: six prompt files shrink by roughly 100 to 170 lines each (about 600 to 900 changed lines) plus about 5 to 8 test files with small edits. Files: the six prompt.txt files above, `internal/roles/{eng_review,security_review,license_review,pm_review,worker_engineer}_test.go`, optionally `roles_test.go`.
