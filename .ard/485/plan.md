# Plan for #485

## Implementation

### Steps
1. `internal/config/tokens_test.go` (existing, package `config`): add `TestTokenCountString`, a table test calling `TokenCount(n).String()` for 0, 1234, 40_000_000 and expecting the plain decimal string. Covers `TokenCount.String` (tokens.go:62).
2. Same file: add `TestTokenCountMarshalYAML`. Call `TokenCount(1_500_000).MarshalYAML()` directly and expect `int64(1500000)` and a nil error. Then round-trip with `yaml.Marshal(struct{ T TokenCount `yaml:"t"` }{...})` and expect `"t: 1500000\n"`, and `yaml.Unmarshal` back to the same value. Import `gopkg.in/yaml.v3`. Covers `TokenCount.MarshalYAML` (tokens.go:86).
3. `internal/config/defaults_test.go` (new, package `config`; or append to an existing test file if one fits): add `TestLabelRunes` with cases "" -> 0, "ard:triage" -> 10, "héllo" -> 5 (bytes 6), "日本語" -> 3, and a 50-rune string equals `MaxLabelRunes`. Covers `LabelRunes` (defaults.go:266).
No production code changes.

### Network inputs
None.

### Test plan
- Command: `go test ./internal/config/ -run 'TestTokenCountString|TestTokenCountMarshalYAML|TestLabelRunes' -v`, then `make lint test`.
- Optional check: `go test -coverpkg=./... ./internal/config/` shows the three functions covered.
- Edge cases: zero value, multibyte runes (rune count differs from byte count), MarshalYAML returns an int (not a string) so a round trip parses.
- Failure cases: none (these functions return no errors except the nil one from MarshalYAML).

### Risk
Low. Tests only; no protected paths, interfaces, migrations or concurrency touched.

### Size
S. Files: `internal/config/tokens_test.go`, `internal/config/defaults_test.go` (new).
