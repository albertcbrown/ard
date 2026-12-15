---
role: engineer
status: done
attempt: 1
---
Builds the close-out comment's log tail from whole blocks of the rendered transcript (about 30 lines, cut mid-block only for one oversized block), scans the excerpt again and fails closed, and updates the heading, goldens and docs/proposal.md. Size M, risk low.

## Open issues
- Part 2 already renders the `.log` from the clean bytes, so the legacy JSONL-only fallback needs no separate path. The plan only adds a test for it.
- #1102 (internal/closeout lint) and #1121 and #1110 (docs/proposal.md) may conflict when merging; the proposal edits are two single sentences.
