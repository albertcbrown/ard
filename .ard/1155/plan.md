# Plan for #1155

## Implementation

### Steps
1. Create `internal/cli/root_test.go` (new, `package cli`). No production code changes.
2. Add `TestNewRoot`: build `app := &App{Version: "1.2.3"}` and call `NewRoot(app)` directly. Assert `root.Use == "ard"`, `root.SilenceErrors`, `root.SilenceUsage`, `root.CompletionOptions.DisableDefaultCmd`, and `root.Version == "1.2.3"`.
3. In the same test, table-check the persistent flags `repo`, `config`, `dry-run` and `log-level` via `root.PersistentFlags().Lookup`. Each must exist, and `log-level` must default to `info`.
4. In the same test, check the subcommand set. Collect `root.Commands()` names and require serve, config, labels, rebuild-state, init, setup, version and the job commands registered in `internal/cli/cmd_job.go`. Take the job names from that file. No `completion` command may be present.
5. Add `TestNewRootVersionTemplate`: call `NewRoot`, then `SetOut` to a `strings.Builder` and `SetArgs([]string{"--version"})`. Run `Execute()`. Expect the output `ard 1.2.3\n`.
6. Add `TestNewRootBindsGlobals`: call `NewRoot` with `app`, run `SetArgs([]string{"--repo","o/r","--dry-run","--log-level","debug","version"})` and `Execute()`. Expect `app.Globals` to hold those values. This proves the flags bind to `app.Globals` and `PersistentPreRunE` runs `setup`.
7. Add `TestNewRootSetupRejectsBadRepo`: run with `--repo foo version`. Expect an error containing `--repo must be "owner/repo"`.

### Network inputs
None.

### Test plan
- Command: `go test ./internal/cli/ -run NewRoot -v`, then `make lint test`.
- Cases: TestNewRoot (metadata, flags, subcommands), TestNewRootVersionTemplate, TestNewRootBindsGlobals, TestNewRootSetupRejectsBadRepo, all in `internal/cli/root_test.go`.
- Edge: `--repo o/` and `--repo a/b/c` already covered by TestRun. Failure case: an invalid log level (`chatty`) returns an error from `NewLogger`. Optionally add it to the setup test.

### Risk
Low. This is a test-only change in one package. No protected paths, no public interface, no migrations and no concurrency.

### Size
S. Files touched: `internal/cli/root_test.go` (new).
