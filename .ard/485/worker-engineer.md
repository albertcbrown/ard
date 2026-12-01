---
role: engineer
status: done
attempt: 1
---
Adds tests for the three functions the missing-tests scanner reported in internal/config: TokenCount.String, TokenCount.MarshalYAML and LabelRunes. No production code changed.

## Changes
- internal/config/tokens_test.go: TestTokenCountString and TestTokenCountMarshalYAML (direct call, yaml.Marshal output, round trip).
- internal/config/defaults_test.go (new): TestLabelRunes with empty, ASCII, accented, CJK and a 50-rune string.

## Testing
Ran `go test ./internal/config/`: passes. gofmt clean. Did not run `make lint test` for the whole repo.

## Open issues
None.
