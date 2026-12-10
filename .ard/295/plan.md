# Plan for #295

## Implementation

### Steps
1. `internal/redact/rules.go`: change `codeRef` (existing, `func codeRef(v []byte) bool`) so the bare-identifier branch (no dot, `len(v) < 32`) also requires a new helper `codeLike(v []byte) bool` (new). Selector-chain handling (dotted, each segment ≤ 24 bytes) and `numeric` stay unchanged. This is option 1 from the issue: it keeps the #254 skips and removes only the part that hides random keys.
2. `internal/redact/rules.go`: add `codeLike`. A bare identifier is code-like only when all hold: (a) at most 2 digits in total, all in one trailing run (`Token2`, `v2`) and none inside the word; (b) split into word segments on `_` and on lower→upper camelCase humps, every segment is at least 3 bytes except a leading one-letter prefix, and there are at most 4 humps/segments; (c) no mixed-case-with-digit pattern. Anything else is not skipped and goes on to the existing `placeholder` and `entropy(v) < entropyThreshold` checks in `scanLine` (`internal/redact/scan.go:101`, no change needed there). The worker tunes the exact thresholds against the test cases below.
3. `internal/redact/rules.go`: rewrite the `generic-assignment` rule comment to state what is skipped (dotted selector chains with segments ≤ 24 bytes; all-digit values; code-like bare identifiers under 32 bytes per `codeLike`; placeholders; upper-case snake env var names) and what is not (quoted values, digit-bearing or random-looking bare identifiers, any value of 32 bytes or more as a bare identifier). Update the `codeRef` doc comment likewise.
4. `internal/redact/scan_test.go`: extend `TestScannerGenericAssignmentTruePositives` with the unquoted cases and `TestScannerGenericAssignmentFalsePositives` with more code samples (see Test plan). Build the secret-looking literals via `randStr` or string concatenation, as the file does, so the repo's own scan is not tripped.

### Network inputs
None.

### Test plan
File `internal/redact/scan_test.go`; command `make lint test` (or `go test ./internal/redact/`).
- Flagged (true positives): `API_KEY=sk3j4h5k6l7m8n9b0v1c2x3z`; `token: a8F3kL9qZ2xV7mN4pR6t`; `secret = ` plus a 16–31 byte `randStr` value; the same with `password` and `auth`; a letters-only random mixed-case 20-byte value.
- Not flagged (existing, must still pass): `u.Tokens`, `w.Token`, `w.WorkerToken.Value`, `TotalTokens: usage.TotalTokens,`, `"tokens": 1106888…` digits, env-name values.
- Not flagged (new, short Go identifiers in code excerpts): `token: tokenCountForRequest`, `secret = newSecretStoreName`, `auth: authorizationHeader`, `Token: refreshTokenValue2`.
- Real agent-log samples (per the lead's note): take a few lines from existing logs under `.ard/*/logs/` (read-only), and add the lines that contain `token`, `key`, `auth` or `secret` assignments as non-finding cases only if they are not real secrets. Run the scan over the whole set of existing logs once locally to count new findings; any new finding needs review.
- Boundaries: a 31-byte and a 32-byte bare random value (both flagged); a value with a placeholder word (`example`) stays skipped; quoted values stay entropy-judged.
- Failure case: an identifier with an interior digit (`tok3nCount`) is flagged only if entropy ≥ 3.5, so low-entropy values stay unflagged.

### Risk
Medium. It changes the security gate for committing logs (CLAUDE.md invariant 7). Too loose a skip leaks secrets; too tight withholds logs. No protected path, public interface, migration or concurrency is involved, and the rule is local to `internal/redact`.

### Size
S–M (about 80–120 changed lines). Files: `internal/redact/rules.go`, `internal/redact/scan_test.go`.
