---
role: engineer
status: needs-human
attempt: 1
---
The request spans starter prompts, close-out parsing and storage, a new command-center screen with actions and golden files, and the digest, plus proposal and docs updates. That is size XL, above the worker's 3,000-line block limit, so no plan was written and a split is proposed.

## Open issues
- Proposed split, in order, one PR each:
  1. Structured reports, part A: the four headings in the worker, triage and reviewer starter prompts under internal/roles. Close-out parses them in internal/closeout (comment.go, with redaction, the 300-character cap and neutralisation) and puts the Decision needed line first in the needs-human comment. Missing headings fall back to today's text. Update the proposal's close-out section. Size M, risk medium.
  2. Structured reports, part B: store the four parts with the close-out record in internal/state, with a migration. This depends on 1. Size M.
  3. Digest: the existing Waiting on you section in internal/digest uses the shared order and the Decision needed line. This depends on 2. Size S to M.
  4. The "Waiting on you" screen: a new view number and key in internal/keymap and internal/ui, the ordering, the detail pane, the badge on the dashboard, and golden files at wide and narrow widths. Size L, risk medium.
  5. Screen actions (release, retry, hold, approve, open) through the controller's effect layer, with y/N prompts and dry-run ledger records. Also update docs/site/command-center.md and keys.md. Size M to L.
- The ordering logic should live in one package that both the digest and the UI import, so the two cannot drift apart.
- Issue #1376 also edits the starter prompts, so step 1 should land after it or be rebased onto it. Issue #1373 touches internal/closeout, internal/digest and internal/ui, so those PRs may conflict.
- The repository's own prompt copies under .ard/triage/, .ard/workers/ and .ard/reviewers/ are human-maintained, and a maintainer must sync them by hand after step 1.
