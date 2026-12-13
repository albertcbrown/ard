# Plan for #844

## Implementation

### Steps
1. New file `internal/ui/glyph_test.go` (package `ui`): add `TestUTF8Locale`, table-driven, calling the existing `utf8Locale()` from `internal/ui/glyph.go`. Each case uses `t.Setenv` for all three of `LC_ALL`, `LC_CTYPE`, `LANG` (set to "" when unused, so the host environment cannot leak in), then asserts the result. No production code changes.
2. In the same file, add `TestGlyph` covering both branches of the existing `glyph(ascii bool, utf, plain string) string` (cheap, same file; `glyph` is already run via stages.go, so this is optional).
3. Run `go test ./internal/ui -run 'UTF8Locale|Glyph'`, then `make lint test`.

### Network inputs
None.

### Test plan
File: `internal/ui/glyph_test.go`. Command: `go test ./internal/ui` and `make lint test`.
- all unset/empty -> false
- LANG=en_US.UTF-8 -> true
- LANG=en_US.utf8 -> true (no hyphen)
- LANG=C -> false; LANG=en_US.ISO-8859-1 -> false
- LC_ALL=C with LANG=en_US.UTF-8 -> false (LC_ALL wins, first non-empty stops the search)
- LC_ALL=en_US.UTF-8 with LANG=C -> true
- LC_ALL empty, LC_CTYPE=C.UTF-8, LANG=C -> true (LC_CTYPE before LANG)
- LC_CTYPE=POSIX, LANG=en_US.UTF-8 -> false
- LANG=EN_US.UTF-8 uppercase -> true (case-insensitive)
- glyph: ascii=true returns plain; ascii=false returns utf.
Edge: empty values must be treated as unset; `t.Setenv` prevents cross-test leakage (tests must not use t.Parallel).

### Risk
Low. Test-only change; no protected paths, interfaces, migrations or concurrency touched.

### Size
S (about 60 lines). Files: `internal/ui/glyph_test.go` (new).
