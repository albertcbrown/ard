# Plan for #1148

## Implementation

### Steps
1. `internal/agent/claude/cli_integration_test.go` (build tag `integration`): add `func countEvents(raw []byte, typ, subtype string) int`, moved verbatim from `real_test.go:161-171` with its doc comment. Its callers are this file and `capture_test.go` (tag `integration && capture`, a subset of `integration`), so one definition serves both. `bytes` and `encoding/json` are already imported here; `head` comes from `parse.go`.
2. `internal/agent/claude/real_test.go`: delete `countEvents` and its comment, and drop the `bytes` import (no other use). `encoding/json` stays (used at line 48).
3. `internal/agent/claude/capture_test.go` (tag `integration && capture`): add `func currentScrubEnv(work, home, configDir, prompt string, secrets ...string) scrubEnv`, moved verbatim from `scrub_test.go:160-169`. Add `os/user` to its imports (`os` is already imported).
4. `internal/agent/claude/scrub_test.go`: delete `currentScrubEnv` and its comment, and drop the `os` and `os/user` imports once nothing else uses them (the grep found only this function; confirm with the build).
Moving the helpers is preferred over a build constraint on a new file or a lint suppression: no new files, and no `nolint`.

### Network inputs
None.

### Test plan
- `make lint test`: default build has no unused findings for these two functions; `TestScrubTranscript` and the real-fixture tests in `real_test.go` still pass.
- `go vet -tags integration ./internal/agent/claude/` and `go vet -tags 'integration capture' ./internal/agent/claude/`: both compile (this proves each caller still finds its helper). Do not run the integration or capture tests themselves; capture makes paid calls.
- Failure case: an unused-import error in either default or tagged build means step 2 or 4 missed an import.

### Risk
Low. Test-only code, no public interface, no protected paths, no concurrency or migrations.

### Size
S (about 30 changed lines). Files: internal/agent/claude/real_test.go, scrub_test.go, cli_integration_test.go, capture_test.go.
