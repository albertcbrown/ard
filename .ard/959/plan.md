# Plan for #959

## Implementation

### Steps
1. `internal/cli/cmd_serve.go` (`newServe`): add exported `var ServeLoopNames = []string{"scanners", "stale", "triage", "workers", "reviewers", "reviewfix", "merger", "prwatch", "janitor", "reaper", "budget", "limits", "digest", "approvals", "issues"}` (new; same order as `knownLoops` in `internal/servecmd/serve.go`). `internal/cli` cannot import `internal/servecmd` (servecmd imports cli), so the list lives here and a servecmd test ties the two together. Note the audit's names are checked against code: the notify loop is named `limits` (`internal/limits/notify`), not `notify`.
2. Same file: change the `--loops` help to `"run only these controller loops (comma-separated: " + strings.Join(ServeLoopNames, ", ") + "); default every loop"`. `strings` is already imported.
3. Same file: change the `--ui` help to `"draw the command center, where you can approve, hold, retry, pause and run jobs now (default: only when stdin and stdout are a terminal)"`. The UI actions were checked in `internal/ui/keys.go` (approve, hold, retry, pause/unpause, run now).
4. `internal/servecmd/serve.go`: no change to behaviour. Optionally set `var knownLoops = ...` unchanged; the new test guards drift.
5. `internal/servecmd/loops_test.go`: add `TestServeLoopNamesMatchKnownLoops` asserting `reflect.DeepEqual(cli.ServeLoopNames, knownLoops)`.
6. `internal/cli/cli_test.go`: add a test that runs `serve --help` and checks the output contains every name in `ServeLoopNames` and the text "approve", and not "read-only".
7. Goldens: grep found no help goldens or other mentions of the old strings outside `cmd_serve.go`; re-run `grep -rn "read-only command center" .` (excluding `.ard/`) in case docs mention it, and update only code/test files.

### Network inputs
None.

### Test plan
- `TestServeLoopNamesMatchKnownLoops` (`internal/servecmd/loops_test.go`): the two lists are equal, so adding a loop to `knownLoops` fails until the help is updated.
- `TestServeHelpLists...` (`internal/cli/cli_test.go`): `serve --help` mentions every loop and no "read-only"; fails if a name is dropped.
- Existing `--loops` parse test (`cli_test.go:215`) must still pass.
- Command: `make lint test` (or `go test ./internal/cli ./internal/servecmd ./cmd/ard`).

### Risk
Low. Help text only; no protected paths, no interface change except one new exported variable in `internal/cli`. No migrations, no concurrency.

### Size
S. Files: `internal/cli/cmd_serve.go`, `internal/cli/cli_test.go`, `internal/servecmd/loops_test.go`.
