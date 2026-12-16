# Plan for #1168

## Implementation

### Steps
1. In `internal/keymap/keymap_test.go` (existing, package `keymap`, already imports `strings` and `testing`), add `func TestNewKeyMapAll(t *testing.T)` after `TestValidate_Conflicts`. It calls the exported `NewKeyMapAll(overrides map[Screen]map[string][]string) (*KeyMap, []error)` by name, which is what the scanner finding requires. No production code changes. Use a local `type ov = map[Screen]map[string][]string` as the neighbouring test does. Cases are listed in the test plan.

### Network inputs
None.

### Test plan
Test command: `go test ./internal/keymap/ -run TestNewKeyMapAll -v`, then `make lint test`.
Table-driven cases in `internal/keymap/keymap_test.go`:
- "nil overrides": input nil. Expect a non-nil map, nil errs, and `k.Validate()` empty.
- "valid override": `ov{ScreenAgents: {"open": {"enter", "l"}}}`. Expect a non-nil map and no errors.
- "build failure": `ov{ScreenGlobal: {"quit": {}}}` (empty key list). Expect nil map and exactly one error containing `empty key list` and `keyboard.global.quit`. Add a second case with an unknown key, `{ScreenGlobal: {"quit": {"shift+q"}}}`, expecting exactly one error.
- "single validation failure": `ov{ScreenAgents: {"why": {"n"}}}`. Expect nil map and an error containing `wake` and `why`.
- "several validation failures": `ov{ScreenAgents: {"why": {"n"}}, ScreenGlobal: {"pause": {"q"}}}`. Expect nil map, `len(errs) >= 2`, and every error text starting with `keyboard.`. Check that the errors mention `why` and `pause` separately. This shows all problems are reported, not only the first.
- Compare with `NewKeyMap` on the same input: it must also fail for the failing cases. Do not assert on the error order, because Validate iterates over a map in `fixedKeys`.

### Risk
Low. This is a test-only change in one file. It touches no protected paths, public interfaces, migrations or concurrency. Error order from Validate can vary with map iteration, so the test must not depend on it.

### Size
S (about 50 changed lines). Files: `internal/keymap/keymap_test.go`.
