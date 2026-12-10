---
role: engineer
status: done
attempt: 1
---
Adds an `h` key to the `ard serve` command center that toggles `ard:needs-human` on the selected issue after a y/N prompt. Release clears the label from the issue and its open ard PR; hold adds it to the issue only. View 2 uses `H` because `h` moves between stage columns.

## Changes
- `internal/ui` (model, keys, stages, view): injected `WithHold` function, prompt state, `y` runs it and any other key cancels, toast on result or error. Works in list views, view 5 and the drill-in. Help lists the key; footers show `h` (`H` in view 2).
- `internal/servecmd/hold.go`: `holdFn` uses the effect layer (dry-run only logs). Release clears only `ard:needs-human` from the issue and its open worker-branch PRs. Wired in `serve.go` and `ui.go`.
- Tests and goldens: `internal/ui/hold_test.go`, `internal/servecmd/hold_test.go`, `hold-release`/`hold-add` goldens, regenerated help goldens.
- `docs/proposal.md`: command-center key list.

## Testing
Ran `go test ./internal/ui ./internal/servecmd`; both pass. Did not rerun the full `make lint test` this round.

## Review findings
- internal/ui/view.go:210 (drill-in prompt never drawn): fixed: the detail frame now replaces its first row with the same prompt line (shared `holdPromptLine` helper); `TestHoldKeyDetail` now renders the frame and checks the prompt text.
- internal/ui/keys.go:91 (detail footer always says h): fixed: the detail footer uses `holdKeyFor(m.view)`.

## Open issues
- The PR is found by listing open PRs and matching the worker branch name; there is no stored issue-to-PR link.
- A successful release wakes the triage loop (outside dry-run).
