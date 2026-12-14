---
role: engineer
status: done
attempt: 1
---
Adds a keys reference page (`docs/site/keys.md`) covering where remaps live, key-name syntax, fixed keys, per-screen overrides, error formats, `ard config keys` and every action with its default keys. A new test fails when the page and the key registry disagree.

## Changes
- `docs/site/keys.md` (new): the page. The action table moved here from configuration.md.
- `docs/site/configuration.md`: the long table and fixed-keys paragraph are replaced by a link to keys.md.
- `docs/site/command-center.md`, `docs/site/security.md`: link to keys.md.
- `docs/proposal.md`: the two pointers to the action table now name keys.md.
- `mkdocs.yml`: nav entry under "The command center".
- `internal/docscheck/keymap.go`, `keys_test.go` (new): `CheckKeymap` compares table rows with `keymap.NewKeyMap(nil)` for every screen (scope, action, keys, description).

## Testing
`go test ./internal/docscheck/` passes, `gofmt` and `go vet` are clean on the new package. Added fixture cases (match, missing row, wrong key, extra row, wrong scope) and a real-page test. The real-page test first failed: the table moved from configuration.md was already stale and lacked `scanner run_now`, `log wrap`, `log scroll_left` and `log scroll_right`; I added them from the registry.

## Open issues
- `make lint test` timed out in this sandbox (2 minute limit), so the full suite and `mkdocs build --strict` were not run. Only the docscheck package was.
- The audit and lead triage said `ard config keys` is a stub; the code shows it merged, so it is documented.
- proposal.md's own key-map action list omits some actions (for example `budget_up`); I left it unchanged.
