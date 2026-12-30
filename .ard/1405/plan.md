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
