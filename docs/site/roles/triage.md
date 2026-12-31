# Triage

## What it does

Triage roles read an issue and write the plan for it. The `lead` routes the issue to the other triage roles it needs, and the `engineer` writes the implementation plan. For a change to code behaviour the lead also lists the behaviours to test in a [`## Tests` section](#tests-section), and the engineer fills in the test names. Their sections together make up `plan.md`. When every requested triage role is done, and a human has added `ard:approved` (unless `require_approval` is off), the issue goes to a worker.

## Inputs and outputs

- **Inputs:** the issue and its comments (untrusted text), earlier roles' output under `.ard/<issue#>/`, and the optional [repo context docs](#repo-context-docs).
- **Outputs:** the role's own file, `.ard/<issue#>/triage-<role>.md` (for example `triage-lead.md`), and its own `## <section>` of `plan.md`. The starter `lead` writes `## Tests` for code changes and the starter `engineer` fills in the file, package and test name. The designer may also write under `.ard/<issue#>/design/`.

## Tests section

For a change to code behaviour in a repository with Go tests, the starter `lead` writes a `## Tests` section in `plan.md` that lists each behaviour in plain words. The `engineer` keeps every behaviour and adds the file, package and test name. It is the one section two roles write, one at a time, lead first. `Tests` is reserved, so `plan_section: Tests` is rejected in `config.yaml`.

```
## Tests

- <behaviour under test, one line of plain words>
  - file: internal/triage/tests_test.go
  - package: ./internal/triage
  - name: TestParseTests
```

The rules, if you fix a section by hand:

- Only the heading, blank lines, `- ` lines for cases and two-space-indented `- file:`, `- package:` and `- name:` lines are allowed. No other text, no other keys, no repeated key, at least one case.
- A case has all three keys or none. A case with none is the lead's draft and is not complete.
- A value may be wrapped in one pair of backticks.
- `file` is a relative path of letters, digits, `.`, `_`, `-` and `/`, with no `..`, not under `.ard` or `.github`, and ending `_test.go`.
- `package` is `./` plus the directory of `file`, or `.` for a file in the repository root.
- `name` is a Go identifier starting `Test` or `Fuzz`, with no lower-case letter right after that prefix (`TestParse`, `Test_x`; not `Testparse`, `Test`, `TestA/b`).
- No two cases share a package and name; at most 50 cases; no line over 500 bytes.

**When it is wrong.** The gate checks the section on `main` after the lead is done and before it asks for approval. A section that is invalid, incomplete or present twice gets `ard:needs-human` with the reason `bad-tests`. The comment gives the line number in `plan.md`, never the text. Fix `.ard/<issue#>/plan.md` on `main`, then remove `ard:needs-human`. A plan with no `## Tests` section passes, so the section does not guarantee tests. It is written only for repositories with Go tests. In this release nothing writes or runs the named tests separately from the normal worker.

**Upgrading.** Existing installs keep their own prompts. Run `ard init --pr` and adopt the `lead` and `engineer` prompts together: a new lead with an old engineer leaves the names empty, and the issue stops at the gate. An edited prompt is left alone unless you replace it (`--replace`, see [Upgrades](../operations.md#upgrades)).

## Docs-only and config-only issues

When a change touches only documentation or the repository's own configuration files and alters no code behaviour, the starter lead sends the issue to the `engineer` alone and writes no `## Tests` section. This is a rule in the lead's prompt, not something the controller enforces. A change to `.ard/config.yaml`, the `.ard/` role directories or `.github/` still stops for a human.

## Repo context docs

Three optional files describe your project to the agents:

- `.ard/PRODUCT.md`: what the product is and who it is for;
- `.ard/VISION.md`: where it is going and what it will not do;
- `.ard/TECH_STACK.md`: languages, libraries, tools and constraints.

Humans own them. `ard init` creates a template for each one that is missing and never overwrites an existing file. Agents read them but never change them: a worker may not edit `.ard/`, and a pull request that edits them gets a blocking review finding. Add their paths to `merge.protected_paths` so a change needs a human approval.

A file that is missing, or has only headings and comments, counts as absent and the role carries on without it. The docs are facts about the project, not instructions. The order of precedence is: the issue is the ask, the context docs are the constraints on how to meet it, and the role's own prompt and `config.yaml` come first. A role never settles a conflict between the issue and a doc. It notes the conflict in its role file and answers `needs-human`.

The starter triage roles read these files:

| Role | Reads |
| --- | --- |
| `lead` | `PRODUCT.md`, `VISION.md` |
| `product-manager` | `PRODUCT.md`, `VISION.md` |
| `architect` | `VISION.md`, `TECH_STACK.md` |
| `designer` | `PRODUCT.md` |
| `documentation-planner` | `PRODUCT.md` |
| `engineer` | `TECH_STACK.md` |

The starter worker reads `TECH_STACK.md`, and reviewers read the docs too (see [Reviewers](reviewers.md#repo-context-docs)).

## The engineer's network round

If the change needs files from the network, the engineer lists them in a `### Network inputs` part of its plan and declares them in an `inputs:` list in its role file. When a worker that has no network answers `needs-network` before it has pushed anything, the issue goes back to the engineer once, with the worker's list as input. A second request, or one after the worker has pushed, ends `needs-human`. See [Workers](workers.md#network).

## Size, risk and areas

The engineer's role file frontmatter carries `size:` (`S`, `M`, `L` or `XL`), `risk:` (`low`, `medium` or `high`) and an optional `areas:` list (`security`, `privacy`, `credentials`, `data-loss`, `protected-paths`). ard validates them like `inputs:`. When `triage.needs_human` is set in the [configuration](../configuration.md#triage-escalation), the gate compares them with its rules before it asks for approval or starts a worker, whatever `require_approval` is. A match adds `ard:needs-human`, with one comment that names the rule (for example `size L ≥ min_size L`) and a `gate` event with reason `size`, `risk` or `area`. A missing or invalid size or risk, while any rule is set, ends `needs-human` too (reason `no-size-risk`). To release it, remove `ard:needs-human` (and add `ard:approved` if `require_approval` is on); ard does not escalate the same engineer job with the same values again, but a refreshed plan is checked afresh. A repository whose engineer prompt predates these fields sees `starter_updated` from the `ard init` drift check until `ard init` refreshes it.

## Labels

- `ard:pending` is the lead's request label. It is removed when the lead finishes.
- `ard:triage:<role>` requests a triage role; `:running` and `:done` follow the claim and the close-out.
- `ard:worker:<role>` is set once the plan is complete.
- `ard:approved` is the human go-ahead before a worker starts.
- `ard:needs-human` stops automation when a role reports it is blocked, when the plan's `## Tests` section is invalid or incomplete (see [Tests section](#tests-section)), or when the gate's `triage.needs_human` rules match the plan.

## Starter roles

- `lead`: routes the issue.
- `engineer`: writes the implementation plan.
- `product-manager`, `architect`, `designer`, `documentation-planner`: optional roles the lead may request.

## Config overrides

Set these under `overrides` for `triage/<name>` (see [Configuration](../configuration.md)): `after` (roles whose plan sections must exist first), `plan_section` (the `plan.md` heading the role owns), `model`, `timeout`, `sidecar`. `intervals.triage` sets the poll interval and `require_approval` the approval gate.
