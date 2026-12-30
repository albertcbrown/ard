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
