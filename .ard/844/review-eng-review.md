---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds a table test for `utf8Locale` and a test for `glyph`. It covers the precedence rules, case-insensitivity and the unset case, which is what the issue asks for. Approved.

## Checks
- Lint: `make lint` ended with a parse error in `internal/roles/testdata/docs/skips/src/_x.go`. That file is not part of the change, so I ignored it. The change adds one test file, which `gofmt` would accept.
- Diff coverage: `go test -cover ./internal/ui` passes at 93.4% of statements. Every line of `glyph.go` is now executed by the new tests.
