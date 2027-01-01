# Plan for #1410

## Design

### Approach
The headings are a contract on the role file body. Prompts ask for them; close-out reads them at render time from the already redacted `Plan.Summary`. No new `Plan` or record field, no state or role-file frontmatter change, so Resume replays the same comment and stage 2 can call the same parser when it stores the parts.

Contract:
- Headings, exactly and in this order: `## Tried`, `## Stuck at`, `## Decision needed`, `## Smallest next step`.
- Written only when the status is `needs-human`, `blocked` or `needs-network`. They go after the opening sentences and before `## Open issues`; every existing body section stays. A `done` report never has them.
- `## Decision needed` is one line naming one decision.

Parse rules:
- Split with the existing `parsePlan`, so headings are case-sensitive level-2 lines and fenced code is text.
- Parse the full `Plan.Summary`, before `cutSummary`.
- Each part is independent: its trimmed section text. A heading that is missing, empty or repeated gives an empty part.
- The decision line is the first non-blank line of `Decision needed`. Empty or `None.` counts as missing.

Rendering, in `RenderComment` only:
- Promote the line only when `Plan.Status` is `needs-human`, `blocked` or `needs-network`, and `Plan.Outcome` is `OutcomeNeedsHuman`, or `OutcomeNeedsNetwork` with `Bounced` false. A job the controller held after a `done` report keeps today's text.
- The line goes directly after the `**ard · stage:role · word**` header, which must stay line 2 (`IsStageComment`). Default form is `**Decision needed:** ` followed by `codeSpan(line, maxReasonRunes)`, which gives one line, the 300-rune cap and neutralisation. A `## UX` section may change the label, not the escaping or the position.
- The rest of the comment is unchanged, including the full body with its headings.
- With no decision line the output is byte-for-byte what it is today.

`RenderReview` needs no change: a needs-human review has no `Plan.Review` and goes through `RenderComment`.

### Affected modules
- `internal/closeout/comment.go`: new exported `Report` type (`Tried`, `StuckAt`, `Decision`, `NextStep`) and new `ParseReport(summary string) Report`; `RenderComment` adds the decision line.
- `internal/closeout/allow.go`: `parsePlan` reused, unchanged.
- `internal/closeout/comment_test.go`: table cases for every parse and gating rule above, including a fenced heading, a repeated heading, `<!--`, `@name`, a backtick, an over-long line, a bounced network job and the unchanged fallback.
- `internal/roles/triage/{lead,engineer,architect,product-manager,designer,documentation-planner}/prompt.txt`, `internal/roles/reviewers/{eng-review,license-review,product-manager-review,security-review}/prompt.txt`, `internal/roles/workers/engineer/prompt.txt`: the body format and the needs-human or blocked examples follow the contract. Keep any existing body length limit.
- `internal/roles` (new test): every starter prompt names the four headings, and its needs-human or blocked examples give a non-empty `ParseReport(...).Decision`.
- `docs/proposal.md`: the close-out text describes the headings, the promoted line and the fallback.
- `docs/site/roles/index.md` (report format) and `docs/site/troubleshooting.md` (the `ard:needs-human` entry): the same, for users.
- Not touched: the owner-maintained prompts under `.ard/`.

If #1376 has landed, keep its trimmed prompt text and add only the headings; they are not enforced by code, so they are not scaffolding to remove.

### ADR
ADR needed: no. It adds an optional body convention with a fallback, reverses no recorded decision, and is recorded in `docs/proposal.md`.
## UX

### Flows
- A maintainer opens a needs-human or blocked issue. The last comment shows, in order: the header line (unchanged, line 2), a blank line, the decision line, a blank line, then everything as today (body with the four headings, reason, network list, request and output lines).
- The decision line appears twice (top and under its heading). That is intended: the body is not edited.
- With no usable decision line, or when the gating rules in "## Design" do not apply, the comment is unchanged. No placeholder and no warning is shown.
- No new command, flag, key or screen.

### Messages
The promoted line, exactly (label bold with the colon inside, one space, then the code span, cut at 300 runes with `…`):

    **Decision needed:** `<first line of the Decision needed section>`

Prompt paragraph, added to each starter prompt where it describes the body. Replace `<statuses>` with the ones that role may write (triage: `needs-human or blocked`; reviewers: `needs-human`; worker: `needs-human, blocked or needs-network`):

    When status is <statuses>, put these four sections after the opening
    sentences and before any other section, with exactly these headings,
    in this order:
    - "## Tried": what you did or checked.
    - "## Stuck at": what stops you.
    - "## Decision needed": one line of plain text, at most 300 characters,
      naming the one decision a maintainer must make. Write "None." when
      there is nothing to decide. The comment shows this line first.
    - "## Smallest next step": the least a maintainer must do to unblock this.
    Keep each part short. Leave all four out of any other report.

Prompt rules:
- Every needs-human, blocked and needs-network example in these prompts carries all four headings, with a real decision line (not `None.`), no markdown in that line.
- Existing sections ("## Routing", "## Checks", "## Open issues") stay, after the four. "## Open issues" does not repeat the four parts.
- Existing body rules and length limits stay as they are.

### Design files
- `.ard/1410/design/needs-human-comment.md`
## Docs

### Docs to change
- `docs/proposal.md`, "The .ard/ contract": add one short new paragraph directly after the "Close-out is resumable." paragraph. It must say:
  - a `needs-human`, `blocked` or `needs-network` report body carries `## Tried`, `## Stuck at`, `## Decision needed` and `## Smallest next step`, after the opening sentences and before other sections, and a `done` report has none;
  - close-out reads them from the redacted body when it renders the comment (nothing new is stored), and puts the first line of `Decision needed` directly under the header as `**Decision needed:**` in a code span, cut at 300 characters;
  - the line is shown only when the job stops for a human on the agent's own report. It is not shown for a first `needs-network` that bounces to triage, or for a job the controller held after a `done` report;
  - a missing, empty, repeated or `None.` section leaves the comment as before. The headings are not validated and never fail a job.
- `docs/site/roles/index.md`, "The role file", after the sentence saying the body becomes the comment: list the four headings in order with one phrase each. Say when to write them, that the `Decision needed` line is shown first (300 characters, plain text, `None.` if there is nothing to decide), and that without it the comment is unchanged. Say the starter prompts ask for them, and a custom or already customised prompt must add them to get the line.
- `docs/site/troubleshooting.md`, "An issue has `ard:needs-human`": after "Read the last comment", say that when the agent gave one, the comment starts with a **Decision needed** line, and the Tried, Stuck at and Smallest next step parts below give the detail. Say a comment without the line is normal (for example, a controller hold) and the reason is in the comment as before. Link to the role-file section of `roles/index.md`.

Describe only this stage: no storing of the parts, digest, "Waiting on you" screen or actions.

### Docs not changed
- `docs/site/labels.md`, `docs/site/index.md`: the meaning of `ard:needs-human` does not change.
- `docs/site/roles/triage.md`, `workers.md`, `reviewers.md`: they rely on the shared report format in `roles/index.md`; statuses and verdicts do not change.
- `docs/site/operations.md`, `command-center.md`, `keys.md`: the digest and screens belong to later stages.
- `docs/site/configuration.md`: no new key.
- `README.md`, `docs/layout.md`, `CLAUDE.md`: no new package, command or invariant.
- `.ard/` role prompts and context docs: owned by people.
## Implementation

### Steps
1. `internal/closeout/comment.go`: add exported `type Report struct{ Tried, StuckAt, Decision, NextStep string }` (new) and `func ParseReport(summary string) Report` (new). Use the existing `parsePlan([]byte(summary))` and read sections with headings `Tried`, `Stuck at`, `Decision needed`, `Smallest next step`; a missing, empty or repeated heading gives an empty part. `Decision` is the first non-blank line of its section, and empty or `None.` gives "". Reason: stage 2 reuses the same parser.
2. `internal/closeout/comment.go`: add unexported `decisionLine(p Plan) string` (new). It returns "" unless `p.Status` is needs-human, blocked or needs-network and `p.Outcome` is `OutcomeNeedsHuman`, or `OutcomeNeedsNetwork` with `!p.Bounced`. Otherwise it returns `"**Decision needed:** " + codeSpan(ParseReport(p.Summary).Decision, maxReasonRunes)`. In `RenderComment`, write it plus a blank line directly after the `**ard · …**` header line (line 2 stays the header, so `IsStageComment` still works). Parse the full `Plan.Summary` before `cutSummary`. Everything else is unchanged, and with no decision the output is byte-identical to today.
3. `internal/closeout/comment_test.go`: add table tests (see Test plan).
4. Prompts (11 files): `internal/roles/triage/{lead,engineer,architect,product-manager,designer,documentation-planner}/prompt.txt`, `internal/roles/reviewers/{eng-review,license-review,product-manager-review,security-review}/prompt.txt`, `internal/roles/workers/engineer/prompt.txt`. Add the designer's paragraph (in `.ard/1410/design/`/UX of this plan) where the body is described, with the statuses each role may write (triage: needs-human or blocked; reviewers: needs-human; worker: needs-human, blocked or needs-network). Give every needs-human, blocked and needs-network example the four headings with a real one-line decision. Word "Decision needed" as one question on one line, with its options when there are any, and "Smallest next step" as the smallest piece of follow-up work (as a follow-up issue would describe it); these follow the parent design and override the UX wording. Keep existing sections after the four and keep each prompt's body length limit. If #1376 has landed, keep its trimmed text and add only the headings.
5. `internal/roles/report_prompts_test.go` (new): for each of the 11 embedded prompts (read through `roles.FS`), assert it names the four headings. Check the closeout import is allowed by `internal/roles/architecture_test.go`; if it is not, assert only the headings and leave the parse check to the closeout tests.
6. Docs: `docs/proposal.md` (new paragraph after "Close-out is resumable."), `docs/site/roles/index.md` (role file section) and `docs/site/troubleshooting.md` (`ard:needs-human` entry), as set out in the Docs section above. Describe this stage only.
7. Run `make lint test`.

### Network inputs
None.

### Test plan
Command: `make lint test` (or `go test ./internal/closeout ./internal/roles`). All in `internal/closeout/comment_test.go` unless noted:
- `ParseReport` with all four sections gives the four parts.
- Missing, empty, repeated and `None.` Decision gives an empty `Decision`; other parts stay independent.
- A heading inside a fenced code block is not parsed.
- `RenderComment` for needs-human, blocked and non-bounced needs-network: line 3 is `**Decision needed:** ` followed by a code span, and `IsStageComment` is still true.
- Bounced needs-network, and a controller hold after a `done` report: comment unchanged.
- Hostile line: `<!--`, `@name`, a backtick and a 400-rune line give a neutralised, single-line span cut at 300 runes.
- No headings: output equals today's golden text.
- `internal/roles/report_prompts_test.go`: all 11 prompts name the four headings.

### Risk
Low. It adds an optional body convention with a fallback. Nothing is stored and no record, state or frontmatter changes. The only sensitive part is agent text rendered into a comment, which goes through the existing `codeSpan` and `sanitize`. No protected paths: the owner-maintained prompts under `.ard/` are not touched. #1376, #1405 and #1406 plan edits to the same files, so rebase conflicts are likely.

### Size
M: about 150 to 280 changed lines. Files: `internal/closeout/comment.go`, `internal/closeout/comment_test.go`, 11 `prompt.txt` files, `internal/roles/report_prompts_test.go` (new), `docs/proposal.md`, `docs/site/roles/index.md`, `docs/site/troubleshooting.md`.
## Requirements

### Requirements
- When an agent stops for a maintainer (`needs-human`, `blocked`, or a `needs-network` that waits for a person), the close-out comment shows the decision the maintainer must make before the rest of the report.
- The starter worker, triage and reviewer prompts under `internal/roles` ask for four report parts: `Tried`, `Stuck at`, `Decision needed`, `Smallest next step`.
- `Decision needed` is one question, with its options when there are any, on one line. `Smallest next step` is the smallest piece of work that would move this forward, as a follow-up issue would describe it. These meanings come from the parent design (#1375) and take precedence over the prompt wording in "## UX" where they differ.
- A report without a usable decision line produces the same comment as today. Missing or malformed headings never fail a job.
- The proposal and the docs site describe what this stage ships.

### Acceptance criteria
1. Each starter worker, triage and reviewer prompt under `internal/roles` names the four headings in the order above, and asks for them only on the stopped statuses that role may write.
2. Those prompts ask for `Decision needed` as one question on one line, with options when there are any.
3. For a `needs-human` or `blocked` report with a decision line, the comment shows `**Decision needed:**` and that line directly under the header, before the report body.
4. The same holds for a `needs-network` that waits for a person. A first `needs-network` that bounces to triage shows no promoted line.
5. The promoted line is taken from the redacted report, stays on one line, is cut at 300 characters, and cannot ping a user, forge an ard marker or act as markup.
6. When the `Decision needed` heading is missing, empty, repeated or `None.`, the comment is identical to today's.
7. A job the controller holds after a `done` report gets today's comment.
8. The header stays on the comment's second line, so ard still recognises it as a stage comment, and the report body and other lines are unchanged.
9. The proposal's close-out text and the docs site pages for role reports and `ard:needs-human` describe the headings, the promoted line and the fallback.
10. `make lint test` passes.

### Out of scope
- Storing the four parts in the close-out record or state (stage 2).
- Changing the digest, adding the "Waiting on you" screen or badge, or adding actions (stages 3 to 5).
- Editing the role prompts under `.ard/`, which people maintain.
- Validating the headings, or adding role-file frontmatter keys or statuses.
- Trimming the prompts beyond adding the headings (#1376).
