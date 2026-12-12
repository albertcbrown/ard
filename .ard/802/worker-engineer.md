---
role: engineer
status: done
attempt: 1
---
Adds unit tests for the three helpers the missing-tests scanner flagged in internal/setupcmd (`operatorToken`, `confirm`, `openBrowser`). `confirm` is split so its prompt logic can be tested without a terminal.

## Changes
- internal/setupcmd/cmd.go: extracted `ask(in, out, prompt)` from `confirm`; behaviour unchanged.
- internal/setupcmd/cmd_test.go: `TestOperatorToken` (PAT, no gh, fake gh ok, not logged in, empty token), `TestAsk`, `TestConfirm` (pipe, closed file, /dev/null).
- internal/setupcmd/createapp_test.go: `TestOpenBrowser` with a fake `open`/`xdg-open` on PATH, plus a missing-opener case.

## Testing
Ran `go vet ./internal/setupcmd` and `go test -cover ./internal/setupcmd`: pass, 82.4% coverage. gofmt reports nothing. I did not run `make lint test`.

## Open issues
- The windows branch of `openBrowser` is untested because Windows is unsupported.
