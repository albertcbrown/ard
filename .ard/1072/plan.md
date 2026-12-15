# Plan for #1072

## Implementation

### Steps
1. `internal/effects/dryrun.go`: replace the import `"crypto/sha1" //nolint:gosec // ...` (line 5) with `"crypto/sha256"`. Keep import order sorted.
2. `internal/effects/dryrun.go`, `(*DryRun).Commit` (line ~273): replace `h := sha1.New() //nolint:gosec` with `h := sha256.New()`. Keep the `fmt.Fprintf` input unchanged. Change `sha := hex.EncodeToString(h.Sum(nil))` to `sha := hex.EncodeToString(h.Sum(nil)[:20])` so the synthetic SHA stays 40 hex characters (git SHA shape). Update the nearby comment to say it is a 20-byte truncated SHA-256 identifier.
3. Confirm no `//nolint` remains in the file (`grep -n nolint internal/effects/dryrun.go`).

### Network inputs
None.

### Test plan
- Existing `internal/effects/effects_test.go:136`: Commit in dry-run returns Synthetic and matches `^[0-9a-f]{40}$`. Unchanged, must pass.
- Existing `effects_test.go:259`: same input gives the same SHA, different input differs. Must pass (determinism preserved).
- No test pins an exact SHA value (grepped for 40-hex literals: none).
- Command: `make lint test`; targeted: `go test ./internal/effects/`.

### Risk
Low. Dry-run-only synthetic identifier; no persisted values are compared. Previously recorded ledger SHAs would differ from recomputed ones, but nothing recomputes them. No protected paths touched.

### Size
S. Files: internal/effects/dryrun.go.
