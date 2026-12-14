---
role: engineer
status: done
attempt: 1
---
Help screens, footers, key-naming box titles and y/N prompts in the TUI now read the effective key map (repo `keyboard:` block, overridden by `.ard/config.local.yaml`) instead of literal key names. With no `keyboard:` block the output is byte-identical, so all existing goldens are unchanged.

## Changes
- `internal/ui/help.go`: help sections are templates with `{action}`, `{action+}` (all keys), `{action:N}` (padded) and `{paging}` tokens. `Model.helpFor`/`helpLines` expand them with the screen's keys. The package-level `helpFor`/`helpLines` stay as wrappers over the default map. The help overlay (`helpLinesFor`) uses the model's map.
- `view.go`: `defaultFooter` is now a method; quit/unpause/confirm/run-now/approve footers and the `[y/N]` prompts (`Model.yn`) show the effective `confirm` key. `enter` = cancel stays fixed.
- `detail.go`, `issuelist.go`, `masterdetail.go`, `timeline.go`, `stages.go` (You column title), `dashboard.go` (box titles), `config.go` (`configFooter` is now a method): hints and footers use effective keys.
- `help_remap_test.go` and `testdata/help-remap-{repo,local}.golden`: new tests.

## Testing
`go test ./internal/ui ./internal/config ./internal/keymap` passes, `go vet ./internal/ui` is clean, and the changed files are gofmt-clean. New tests: remapped help goldens loaded from the repo file and from the local file (local wins over repo), a default-help check that no token is left unexpanded, remapped footers and prompts, and an 80-column width check with long remapped keys. I did not run the full `go test ./...`: it timed out in this environment.

## Open issues
- Help rows that carry two keys, such as "j/k  down/up", show only the first key of each action, and column alignment can shift when a remapped key is wider than the default.
- Input-mode text, the esc/?/ctrl+c rows and the "1-6" digits in some help rows stay literal because they are fixed or fall outside the mapped actions.
- Job-page help "up/down  j/k" and the generic fallback `helpText` stay literal.
- The "nothing to open here" toast and the run-now toast do not name keys, so they are unchanged.
- No docs change: the plan leaves that to stage 5 (#872).
