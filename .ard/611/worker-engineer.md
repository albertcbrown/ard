---
role: engineer
status: done
attempt: 1
---
Replaces the invalid-UTF-8 string literal in `TestEscapesInert` with a valid `\u009b` rune check plus a raw-byte `IndexByte` check, so staticcheck SA1011 no longer fires and the test's intent is unchanged.

## Changes
- `internal/ui/ui_test.go`: the escape check now uses `strings.ContainsAny(stripped, "\x1b\x07\u009b") || strings.IndexByte(stripped, 0x9b) >= 0`.

## Testing
- `go test ./internal/ui` passes; gofmt is clean.
- `make lint` stops at `go vet` with a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a file this change does not touch. staticcheck was therefore not run here.

## Open issues
- `make lint` fails at `go vet` on a testdata file unrelated to this change, so I could not confirm SA1011 is gone through the lint target. The literal that triggered it is removed.
