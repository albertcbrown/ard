---
role: engineer
status: done
attempt: 1
---
Adds view 5, the calm view, as a new pure renderer in `internal/ui/calm.go`. It has a status sentence, a Do next card, waiting lists and tick and cost lines. It also adds an ASCII glyph fallback, `j`/`k`/`enter` handling and goldens at three sizes with idle and busy fixtures. Size M to L, risk low to medium.

## Open issues
- The plans for views 1 to 4 add the same `Model.ascii` field and glyph fallback, so the PRs should merge one at a time and share one helper.
- The design's vim-style status line is already covered by the existing frame, which the plan keeps unchanged as the lead asked.
- Re-run (`R`) has no action yet, so the plan omits that hint.
