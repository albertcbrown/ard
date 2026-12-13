---
role: engineer
status: done
attempt: 1
---
Moves the job page and scanner page key handlers onto the registry's actions, so remapped keys work and the old keys go inert. Footer hints show the effective keys when any are remapped.

## Changes
- internal/ui/jobpage.go, scannerpage.go: `jobKey` and `scannerKey` switch on `m.act(screen, key)` (back, move_down, move_up, open, page_down, page_up, help, quit). New `pageHint` helper returns the original text when the keys are default and the effective keys otherwise.
- internal/ui/view.go: job and scanner footers use `pageHint`.
- internal/ui/keys_remap_test.go: remap tests for job and scanner keys (new key works, old key inert, esc still goes back) and a footer test.
- No change to runnow.go (already action-based, enter cancels the prompt) or dashboard_limits.go (no key handler; its case arms are API field names). Static help rows in help.go left as is.

## Testing
`go vet` and `go test ./...` in internal/ui and internal/keymap pass; existing goldens are unchanged. Early test runs failed only because of invalid remaps in my new tests (fixed). I did not run `make lint test`.

## Open issues
- Hint rule: when keys are remapped the hint uses the first key of each action; with defaults it keeps the arrow text.
- #868, #869 and #900 touch nearby code.
