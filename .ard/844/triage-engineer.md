---
role: engineer
status: done
attempt: 1
---
Adds a table-driven test in a new internal/ui/glyph_test.go that covers the locale helper's variable order, empty values and non-UTF-8 values, plus a small test of the glyph helper. Size S, risk low.

## Open issues
- The helper has no callers anywhere in the repository (only glyph is used, in stages.go), so it is dead code. Deleting it would also clear the finding. This plan tests it as the lead suggested; a maintainer may prefer deletion.
- Issue 843 also adds tests in internal/ui. If it creates glyph_test.go too, the branches would conflict.
