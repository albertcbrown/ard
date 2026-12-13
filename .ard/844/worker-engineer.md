---
role: engineer
status: done
attempt: 1
---
Adds unit tests for the locale helper in internal/ui so the missing-tests finding for it is cleared. No production code changes.

## Changes
- internal/ui/glyph_test.go (new): table-driven TestUTF8Locale (variable order, empty values, non-UTF-8, case-insensitivity, utf8 without hyphen) using t.Setenv for all three variables; TestGlyph covers both branches of glyph.

## Testing
Ran `go test ./internal/ui` (pass) and `go vet ./internal/ui` (clean). Did not run `make lint test`.

## Open issues
- utf8Locale has no callers in the repo, so it is dead code. I tested it as the plan says; a maintainer may prefer deleting it.
- Issue 843 may also add tests in internal/ui; a glyph_test.go there would conflict.
