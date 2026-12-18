---
role: engineer
status: done
attempt: 1
---
Adds a test that calls NewKeyMapAll by name, so the missing-tests scanner finding is cleared. No production code changes.

## Changes
- internal/keymap/keymap_test.go: new table-driven `TestNewKeyMapAll` covering nil overrides, a valid override, build failures (empty key list, unknown key), one validation failure, and several validation failures reported together. It also checks NewKeyMap fails on the same failing inputs. It does not depend on error order.

## Testing
Ran `go test ./internal/keymap/` and `go vet ./internal/keymap/`; all pass. gofmt reports nothing. I did not run the full `make lint test`.

## Open issues
None.
