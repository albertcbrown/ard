---
role: engineer
status: done
attempt: 1
---
Adds direct tests for PRURL, Model.View and OpenBrowser in internal/ui, so the scanner's three missing-tests findings are covered. No production code changes.

## Changes
- internal/ui/keys_test.go (new): TestPRURL, TestIssueURL, TestModelView (AltScreen set, content equals Render(m)), TestOpenBrowser (a stub opener script in a temp dir on PATH records the URL, so no real browser starts) and TestOpenBrowserMissingOpener (error when no opener is on PATH).

## Testing
Ran `go test ./internal/ui/ -race`: passes. gofmt reports nothing. I did not run `make lint test`.

## Open issues
- The stub's PATH also includes /bin and /usr/bin so the script's `mv` and `printf` resolve; the real opener is not reachable there on Linux unless installed in those directories, but the stub comes first.
