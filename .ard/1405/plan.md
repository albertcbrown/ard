# Plan for #1405

## Design

### Approach
**Ownership.** `## Tests` is the one `plan.md` section with two writers, the starter `lead` and `engineer`. They are claimed one at a time, lead first. Every other section keeps a single owner. Grant it in code, by role name; do not add a config key.

- The lead creates `plan.md` (starting `# Plan for #N`) with `## Tests` when the status is done and the change alters code behaviour.
- The engineer refines that section in place and still owns `## Implementation`. It keeps every behaviour line and adds file, package and name. If the lead wrote no section, the engineer adds none.
- On a lead re-run (network round), the lead keeps names already filled in.
- `Tests` is reserved: config load rejects it as a `plan_section`.

**Format** (put it verbatim in the proposal and both starter prompts):

```
## Tests

- <behaviour under test, one line of plain words>
  - file: internal/triage/tests_test.go
  - package: ./internal/triage
  - name: TestParseTests
```

**Parsing** (pure, in `internal/triage`):

- Besides the heading, only blank lines, `- ` case lines and two-space-indented `- key: value` lines are allowed. Anything else is invalid, including other keys, duplicate keys and a section with no cases.
- A case has all three keys or none. None is the lead's draft, which parses but is not complete.
- One surrounding pair of backticks on a value is stripped.
- `file`: clean relative path with the character rules of `cleanInputPath` (not under `.ard` or `.github`), ending `_test.go`.
- `package`: `./<dir of file>`, or `.` for the module root.
- `name`: ASCII identifier starting `Test` or `Fuzz`, with no lower-case letter directly after the prefix. No `/`, spaces or regex characters, so stage 3 can pass it to `go test -list` and `-run`.
- Reject a duplicate (package, name) pair, more than 50 cases, and a line over 500 bytes.
- Errors carry a fixed text and a line number only, never plan text.

**Where validation runs.** In the fan-in gate, on `plan.md` from `main`, where the `no-plan` check is now (only for an `fReady` verdict, before escalation and approval).

- No `## Tests` section: pass. This covers docs-only and config-only issues and installs with older prompts. It is also the contract for stage 2: no section means no test stage.
- Section invalid, incomplete or present twice: `gateHuman` with a new fixed reason `bad-tests`. The comment names the line number and says a maintainer can fix `plan.md` on `main` and remove `ard:needs-human`, plus the standard options.

**Docs-only and config-only routing.** This is the lead's judgement, so it is a starter lead prompt rule, not controller code. When the change touches only documentation or the repository's own configuration files and alters no code behaviour, `next` is exactly `[triage:engineer]` (plus any `review:` entries), `worker` is `engineer`, and no `## Tests` section or `plan.md` is written. This overrides the typical routing list. `.ard/config.yaml`, `.ard/` role directories and `.github/` remain `needs-human`. In a repository without Go tests, the lead writes no `## Tests` section either.

**Prompts.** Change only the minimum in the starter lead and engineer prompts under `internal/roles/triage/`, including the lead's "write exactly one file" rule. Do not edit `.ard/triage/`. Stages 2 to 5 (worker hand-off, red/green gates, review routing, `test-engineer` role) are out of scope.

### Affected modules
- `internal/config/load.go`: new exported constant `TestsSection = "Tests"`; reject it in `checkPlanSection` (built-in sections are unaffected).
- `internal/closeout/allow.go`: `Writable.Section string` becomes `Sections []string`; `WritableFor` adds `TestsSection` for triage `lead` and `engineer`; `sectionOf` becomes `sectionsOf`; `checkPlan` accepts the set of owned sections and applies the duplicate and setext checks to each.
- `internal/closeout/plan_merge.go` and `commit` in `closeout.go`: merge each owned section. A section the job did not change (compared with its base, or absent from both) must keep the `main` copy, so a lead or engineer that never touched `## Tests` cannot drop it. If the merge func has no base copy, limit the merged sections when the files are staged.
- `internal/closeout/allow.go` (or new `plan.go`): new exported helper that returns a named section's text and count through `parsePlan`, so `triage` does not parse headings a second way.
- `internal/triage/tests.go` (new): `TestCase`, `ParseTests` and a completeness check; `tests_test.go` (new), table-driven.
- `internal/triage/loop.go`, `fanin.go`: replace `Deps.PlanExists` with `PlanText(ctx, issue) ([]byte, bool, error)`; add reason `rBadTests` and its `gateHuman` case.
- `internal/servecmd/triage.go`: `planExists` becomes `planText`; update `network_e2e_test.go` and `internal/triage/harness_test.go`.
- `internal/roles/triage/lead/prompt.txt`, `internal/roles/triage/engineer/prompt.txt` and any prompt tests in `internal/roles`.
- `docs/proposal.md`: the `.ard/` contract (tree comment, write table, one-owner wording, the lead's row), Triage loop (format, gate check, docs-only routing).
- `docs/site/roles/triage.md`: the Tests section, the `bad-tests` stop, docs-only routing, and that existing installs need `ard init` to adopt the new prompts.

### ADR
ADR needed: no. The design is recorded in `docs/proposal.md`, the repository's source of truth, which this change updates.
## Docs

Describe only what this stage ships: no test stage, red/green gates, test-file guard or `test-engineer` role.

### Docs to change
- `docs/proposal.md`, "The .ard/ contract":
  - Tree comment and the "every file has one owner" wording: `plan.md` sections have one owner each, except `## Tests`, shared by the starter `lead` and `engineer` (claimed one at a time, lead first).
  - "Who may write what" table: `triage:lead` may write its role file and `## Tests`; `engineer` may write `## Implementation` and `## Tests`. The grant is code, by role name. `Tests` cannot be claimed with `plan_section`.
  - The two close-out paragraphs after "Network needs" ("A worker's inputs ...", "Close-out checks `plan.md` ..."): each owned section is checked and merged; a section the job did not change keeps the `main` copy.
- `docs/proposal.md`, "Triage loop":
  - Add the Design section's format block verbatim and its parsing rules (allowed lines, all three keys or none, rules for `file`, `package` and `name`, duplicates, 50 cases, 500-byte lines, error = fixed text plus line number).
  - Starter lead paragraph: it may also write `## Tests` in `plan.md`, when the status is done, the change alters code behaviour and the repository has Go tests. Add the docs-only and config-only rule: `next` is `[triage:engineer]` plus any `review:` entries, `worker: engineer`, no `plan.md` from the lead. `.ard/config.yaml`, role directories and `.github/` stay `needs-human`.
  - Starter engineer paragraph: it fills in file, package and name in an existing `## Tests`, keeps every behaviour line and adds no section of its own.
  - Gate paragraph: after the `no-plan` check and before escalation and approval, a `## Tests` section on `main` that is invalid, incomplete or duplicated gets `ard:needs-human`, reason `bad-tests`. No section passes.
  - Role table (`lead` row: `## Tests` for code changes) and the "Each triage role owns one `##` section" paragraph: state the `Tests` exception.
- `docs/proposal.md`, "Guardrails", "Agents write only their own files": "a `plan.md` section" becomes "its `plan.md` sections".
- `docs/site/roles/triage.md`:
  - "What it does" and "Inputs and outputs": the lead writes `## Tests` for code changes and the engineer fills in the names.
  - New section `## Tests section`: the format block; the rules a maintainer needs to fix it by hand (all of them, briefly); the `bad-tests` stop and its release (fix `.ard/<issue#>/plan.md` on `main`, remove `ard:needs-human`); no section passes, so it does not guarantee tests; written only for repositories with Go tests; in this stage nothing writes or runs the named tests separately from the normal worker.
  - New short part on docs-only and config-only issues: the starter lead sends them only to the engineer, with no Tests section. It is a prompt rule, not enforced by code. Changes to `.ard/config.yaml`, role directories or `.github/` still stop for a human.
  - Upgrading (in the Tests section): run `ard init --pr` and adopt the `lead` and `engineer` prompts together. A new lead with an old engineer leaves names empty and stops at the gate. An edited prompt is left alone unless replaced (`--replace`, link to `../operations.md#upgrades`).
  - "Labels": add an invalid Tests section to the causes of `ard:needs-human`.
- `docs/site/roles/index.md`, "The write allowlist": the starter `lead` and `engineer` may also write `## Tests`.
- `docs/site/configuration.md`, `plan_section` row: `Tests` is reserved and config load rejects it, including in an existing custom role.
- `docs/site/troubleshooting.md`, "An issue has `ard:needs-human`": add an invalid or incomplete `## Tests` section to the common reasons, linking to the new section in `roles/triage.md`.
- `docs/site/getting-started.md`, the "File an issue" paragraph: say triage writes `plan.md` (not "the lead"), since a docs-only issue gets its plan from the engineer.

### Docs not changed
- `README.md`, `docs/site/index.md`: their one-line summary (triage writes `plan.md`) stays true.
- `docs/site/labels.md`: no new label.
- `docs/site/operations.md`: the existing upgrade and drift text already covers adopting starters.
- `docs/site/roles/workers.md`, `docs/site/roles/reviewers.md`: worker and reviewer behaviour is unchanged in this stage.
- `docs/layout.md`, `CLAUDE.md`: no new package or invariant.
- No ADR, per the Design section.
## Implementation

Build and test: `make lint test` (CLAUDE.md, Makefile). Prompt files change only under `internal/roles/triage/`; `.ard/triage/`, `.ard/config.yaml` and `.github/` are not touched. #1376 also edits `docs/proposal.md` and `internal/roles/triage/engineer/prompt.txt`, so rebase on `main` first and keep the edits to those two files small and separate from its hunks.

### Steps

1. `internal/config/load.go`: add exported `const TestsSection = "Tests"`. In `checkPlanSection(s string) string` add a case `s == TestsSection` returning `"Tests is reserved for the starter lead and engineer"`. Check that no built-in role in `internal/roles` declares `plan_section: Tests`. Test in `internal/config/load_test.go`.
2. `internal/closeout/allow.go`: change `Writable.Section string` to `Sections []string`. `WritableFor(n, stage, role, section)` keeps its signature; for stage triage it sets `Sections` to `[section]` (when non-empty) and, for role `lead` or `engineer`, appends `config.TestsSection`. Replace `sectionOf` with `sectionsOf(rs, stage, role) []string` (same logic through `WritableFor`'s rule). `checkWrites` uses `len(w.Sections) > 0`. `checkPlan(base, baseOK, cur, own []string)`: apply the duplicate and setext checks to every owned heading, and make `others` skip every owned heading. Update the callers in `allow_test.go` and `internal/roles/triage_roles_test.go` (`w.Section` becomes `w.Sections`).
3. `internal/closeout/allow.go` (next to `parsePlan`): new exported `PlanSection(plan []byte, heading string) (text string, count int)`. It returns the section text (heading line included) of the first match and the number of matches, using `parsePlan`, so fenced code and closing `#` runs are handled one way only.
4. `internal/closeout/plan_merge.go`: `mergeOwnSection(own string)` becomes `mergeOwnSections(own []string)`. A section is taken from `mine` only when listed in `own`; every other section, and every owned section the job did not change, keeps the `main` copy. Because the merge func has no base copy, `commit` in `closeout.go` computes the changed set first: for each owned heading, compare `PlanSection` of the staged file with the base copy (`c.d.BaseFile(ctx, rec.Job.Worktree, rec.Job.BaseSHA, planPath, maxFileBytes)`, absent counts as empty) and pass only the changed headings. If the staged file has an owned section that is absent on `main` and unchanged, it is not added. Keep the fail-closed errors (setext line or duplicate in any owned section on `main`).
5. `internal/triage/tests.go` (new), pure, no I/O. `type TestCase struct { Line int; Behaviour, File, Package, Name string }`; `func ParseTests(section string) ([]TestCase, error)`; `func Complete(cs []TestCase) error`; `type TestsError struct{ Line int; Msg string }` whose `Error()` is a fixed text plus the line number only, never plan text. Rules exactly as in the Design section: allowed lines (heading, blank, `- ` case, two-space `- key: value`), keys file/package/name only, no duplicate keys, at least one case, all three keys or none (none parses, `Complete` rejects it), one surrounding backtick pair stripped, `file` rules (clean relative, the `cleanInputPath` character set in `internal/triage/inputs.go`, not under `.ard` or `.github`, ends `_test.go`), `package` equals `./<dir>` or `.`, `name` matches `^(Test|Fuzz)([^a-z]...)` as an ASCII identifier with no lower-case letter right after the prefix, duplicate (package, name), over 50 cases, line over 500 bytes. Add `func CheckPlanTests(plan []byte) (present bool, err error)` that uses `closeout.PlanSection(plan, config.TestsSection)`: count 0 returns `(false, nil)`, count over 1 returns an error, otherwise it parses and checks completeness.
6. `internal/triage/loop.go`: replace `Deps.PlanExists` with `PlanText func(ctx context.Context, issue int) ([]byte, bool, error)`. `internal/triage/fanin.go`: add `rBadTests = "bad-tests"`; in the gate (current `PlanExists` block, before `gateEscalate`) call `PlanText`; missing file keeps `rNoPlan`; otherwise `CheckPlanTests`, and an error goes to `gateHuman` with `rBadTests`. `fanInResult` needs a `Line int` (or the gate carries the error) so the comment can name the line. The new case in `gateHuman` has marker `<!-- ard:triage gate=bad-tests job=... -->`, says the `## Tests` section in `.ard/<n>/plan.md` is invalid, incomplete or duplicated at line N, and that a maintainer can fix `plan.md` on `main` and remove `ard:needs-human`, plus the standard options. Check `escalate.go` and any switch over reasons (grep `rNoPlan`) for needed cases.
7. `internal/servecmd/triage.go`: `planExists` becomes `planText(w)` returning `g.FileAt` bytes (same fetch, same `closeout.MaxRoleFileBytes` cap). Update `internal/servecmd/network_e2e_test.go:240` and `internal/triage/harness_test.go:308` (`h.noPlan`, `h.planErr`, plus a new `h.planBody map[int][]byte` default of a plan with no Tests section).
8. `internal/roles/triage/lead/prompt.txt`: add the format block verbatim, the rule to write `## Tests` when the status is done, the change alters code behaviour and the repository has Go tests (keep names already filled in on a re-run); the docs-only and config-only rule (`next` exactly `[triage:engineer]` plus any `review:` entries, `worker: engineer`, no plan.md, no Tests); change "write exactly one file" to allow `plan.md` with only `## Tests`. `internal/roles/triage/engineer/prompt.txt`: fill in file, package and name in an existing `## Tests`, keep every behaviour line, add no section if none exists. Run `internal/roles` prompt tests and fix any that pin prompt text.
9. Docs, per the Docs section above: `docs/proposal.md` (contract tree comment and one-owner wording, write table, the two close-out paragraphs, Triage loop format, gate paragraph, starter lead and engineer paragraphs, role table, Guardrails wording), `docs/site/roles/triage.md` (new `## Tests section` and docs-only part, labels), `docs/site/roles/index.md`, `docs/site/configuration.md`, `docs/site/troubleshooting.md`, `docs/site/getting-started.md`. Describe only this stage. Run the docs check (`internal/docscheck` via `make test`) for links and anchors.

### Network inputs
None.

### Test plan
Command: `make lint test` (or `go test ./internal/triage ./internal/closeout ./internal/config ./internal/roles ./internal/servecmd`).

- `internal/triage/tests_test.go`, `TestParseTests` (table): valid three-key case; two cases; backticked values; draft case with no keys (parses); `Complete` rejects the draft; heading only (no cases); stray prose line; unknown key; duplicate key; partial keys (one or two); `file` absolute, with `..`, under `.ard/`, under `.github/`, not `_test.go`, bad characters; `package` not matching the file's dir, `.` for a root file; `name` `Testfoo`, `Test_x` (allowed), `TestA/b`, with a space, `Benchmark`, `Test` alone (reject); duplicate (package, name); 51 cases; a 501-byte line. Each failure asserts the line number and that the error text contains no plan text.
- `TestCheckPlanTests`: no section (not present); two `## Tests` sections (error); Tests inside a fenced block (not a section); valid.
- `internal/triage/fanin_test.go` / `gate_test.go`: ready verdict with no Tests section proceeds; invalid section gives `ard:needs-human` with the `bad-tests` marker and the line number; incomplete draft gives `bad-tests`; no plan still gives `no-plan`; `PlanText` error is returned; dry-run unchanged.
- `internal/closeout/allow_test.go`: `TestWritableFor` for lead and engineer gets `[Section, Tests]`, other triage roles only their own, non-triage none. `checkPlan`: lead may add or edit `## Tests`; may not touch `## Implementation`; engineer may edit both; duplicate Tests rejected; setext line in Tests rejected.
- `internal/closeout/plan_merge_test.go`: an unchanged Tests section keeps the `main` copy; a changed one replaces it; an owned section another role changed on `main` is not reverted; duplicate on `main` fails closed.
- `internal/config/load_test.go`: custom role with `plan_section: Tests` is rejected with the key named; other sections still pass.
- `internal/roles`: prompt tests still pass; add a check that the lead prompt contains the format block.
- Edge: a plan.md at `MaxRoleFileBytes`; CRLF line endings in the section.

### Risk
Medium. It changes the close-out write allowlist and the plan.md merge (data-loss risk if a section is dropped), the fan-in gate that every issue passes, a `Deps` field and the stored plan format later stages build on. Config load now rejects `Tests` as a `plan_section`, which could break a custom role. No `.ard/` protected path is edited by the worker; the repository's own prompts need a maintainer to adopt the starters. No migration; no concurrency change beyond the committer's existing merge callback.

### Size
L (about 900 to 1,400 changed lines, including tests and docs). Files: `internal/config/load.go`, `internal/closeout/{allow.go,plan_merge.go,closeout.go}`, `internal/triage/{tests.go,loop.go,fanin.go}`, `internal/servecmd/triage.go`, the two starter prompts, their tests, and the docs files listed in step 9.
## Requirements

### Requirements
- For a change to code behaviour in a repository with Go tests, the plan has a `## Tests` section listing each behaviour to test in plain words. The starter lead writes the behaviours; the starter engineer adds the file, package and test name for each, keeping every behaviour.
- ard does not start a worker or ask for approval when that section is invalid or unfinished. It asks a maintainer for help and says where the problem is and how to release the issue.
- Docs-only and config-only issues go to the engineer alone, with no `## Tests` section.
- Plans with no `## Tests` section, including those from older prompts, proceed as today.
- The proposal and docs site describe this, including how an existing install adopts the new lead and engineer prompts.

### Acceptance criteria
1. A lead or engineer job that adds or edits `## Tests` closes out successfully. Any other role that changes it fails the job.
2. A job that leaves `## Tests` unchanged does not remove or revert the copy on `main`.
3. A section where every behaviour has a valid file, package and test name, in the format in "Design", passes the gate.
4. A section that is malformed, empty, duplicated or missing any file, package or name gets `ard:needs-human` with reason `bad-tests`. No approval request is posted and no worker starts.
5. The `bad-tests` comment gives the line number as counted in `plan.md` (for a duplicated section, the line of the second heading), quotes no plan text, and says how to fix and release the issue.
6. A plan with no `## Tests` section passes the gate as before.
7. Config load rejects a custom role with `plan_section: Tests` and names the key.
8. The starter lead prompt routes a docs-only or config-only issue to `triage:engineer` only (plus any `review:` entries) with worker `engineer`, and tells the lead to write no `## Tests` section. A change under `.ard/config.yaml`, the `.ard/` role directories or `.github/` still ends `needs-human`.
9. The proposal and docs site state the format, the gate stop and its release, the docs-only routing and the prompt upgrade step, and `make lint test` passes.

### Out of scope
- Running or checking the named tests, including whether the files or tests exist.
- A test-engineer role, worker ordering or hand-off, red/green gates, a test-file edit guard or review routing (stages 2 to 5).
- Requiring a `## Tests` section for code changes in controller code.
- Test formats for languages other than Go.
- Editing `.ard/triage/`, `.ard/config.yaml` or `.github/`.
