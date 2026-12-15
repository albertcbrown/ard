
## Implementation

### Steps
1. `internal/redact/rules.go:138`: change `len(s) < 3 && !(i == 0 && len(s) == 1)` to `len(s) < 3 && (i != 0 || len(s) != 1)`.
2. `internal/redact/truncate.go:16` (`capReader`): change `err != nil && !(err == io.EOF && size == 0)` to `err != nil && (err != io.EOF || size != 0)`.
3. `internal/redact/truncate_test.go:52`: change `!strings.HasPrefix(in, string(hd)) && !(i > 0 && hd[i-1] == '\n' && strings.HasPrefix(in, string(hd[:i-1])))` to `!strings.HasPrefix(in, string(hd)) && (i <= 0 || hd[i-1] != '\n' || !strings.HasPrefix(in, string(hd[:i-1])))`.
Each is a pure De Morgan rewrite; the truth tables must stay identical (the package redacts logs and must fail closed). Keep short-circuit order so `hd[i-1]` is only evaluated when `i > 0`.

### Network inputs
None.

### Test plan
- Existing tests in `internal/redact` pass unchanged: `go test ./internal/redact/...`, then `make lint test`.
- Lint: the three QF1001 findings no longer appear in `make lint`.
- Edge cases covered by existing tests: size == 0 with io.EOF, single-character first segment, head ending on a newline. No new tests are needed.

### Risk
Low: boolean rewrites with unchanged semantics. The redact package is security-sensitive (fail-closed log redaction), so check the rewritten conditions carefully. No protected paths, interfaces or migrations touched.

### Size
S. Files: internal/redact/rules.go, internal/redact/truncate.go, internal/redact/truncate_test.go.
