---
role: engineer
status: done
attempt: 1
---
Adds an `h` key to the `ard serve` command center that toggles `ard:needs-human` on the selected issue after a y/N prompt. Release clears the label from the issue and its open ard PR; hold adds it to the issue only. View 2 uses `H` because `h` moves between stage columns.

## Changes
- `internal/ui` (model, keys, stages, view): injected `WithHold` function, prompt state, `y` runs it and any other key cancels, toast on result or error. Works in list views, view 5 and the drill-in. Help lists the key; footers show `h` (`H` in view 2) when the action is wired.
- `internal/servecmd/hold.go`: `holdFn` uses the effect layer (so `--dry-run` only logs and the toast says so). Release finds open PRs whose worker branch names the issue, and clears only `ard:needs-human`; other hold labels are untouched. Wired in `serve.go` and `ui.go`.
- Tests and goldens: `internal/ui/hold_test.go`, `internal/servecmd/hold_test.go` (GitHub fake), new `hold-release`/`hold-add` goldens, regenerated help goldens.
- `docs/proposal.md`: command-center key list.

## Testing
`make lint test` passes. Added table-driven key tests (prompt text, y/other keys, view 2 `H`, drill-in, nil func, error toast), servecmd tests (release with and without PR, other PR and labels untouched, hold issue-only, dry-run no change, ListPRs error) and golden frames.

## Open issues
- The PR is found by listing open PRs and matching the worker branch name; there is no stored issue-to-PR link.
- A successful release wakes the triage loop (outside dry-run).
