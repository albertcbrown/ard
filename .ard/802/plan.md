# Plan for #802

## Implementation

### Steps
1. `internal/setupcmd/cmd.go` (small seam, behaviour unchanged): split `confirm` so the prompt/answer part is testable without a terminal. Keep `confirm(in *os.File, out io.Writer) func(string) (bool, error)` with the `Stat`/`ModeCharDevice` check, and move the rest into new `ask(in io.Reader, out io.Writer, prompt string) (bool, error)` (prints `"%s [y/N] "`, reads one line, returns true for `y`/`yes` case-insensitively, returns the error only when nothing was read). Reason: a real tty cannot be faked in a unit test; `/dev/null` is a char device but only exercises EOF.
2. `internal/setupcmd/cmd_test.go`: add tests for `operatorToken`, `confirm` and `ask` (cases in Test plan). For the gh fallback use a fake `gh` shell script written to `t.TempDir()` and `t.Setenv("PATH", dir)`; `operatorToken` calls `github.GhFallback(ctx, exec.LookPath, github.ExecRun, ...)`, so no production change is needed and the real gh is never called.
3. `internal/setupcmd/createapp_test.go`: add `TestOpenBrowser` that puts a fake `open` (darwin) or `xdg-open` (other) script in a temp dir on `PATH` via `t.Setenv`, calls `openBrowser(url)`, and checks the script ran. Skip the windows branch (unsupported per PRODUCT.md Non-goals). The fake script must write its argument to a file in the temp dir; poll briefly for the file, because `openBrowser` only `Start`s the process.
4. Run `go test ./internal/setupcmd/...`, then `make lint test`.

### Network inputs
None.

### Test plan
File `internal/setupcmd/cmd_test.go` (table-driven, no network):
- `operatorToken` with `*github.TokenAuth{Value:"pat"}`: returns "pat", nil; PATH empty so gh is not touched.
- `operatorToken` with another `github.Auth` and PATH holding no `gh`: error `github.ErrNoGh` (use `errors.Is`).
- Fake `gh` that exits 0 and prints `tok\n` for `auth status` and `auth token`: returns "tok"; Stderr buffer holds the notice but not the token.
- Fake `gh` whose `auth status` exits 1: `github.ErrGhNotLoggedIn`.
- Fake `gh` printing nothing for `auth token`: error.
- `confirm` with a pipe (`os.Pipe`) or regular file: returns false, nil, and nothing is written to `out`.
- `confirm` with a closed file: Stat fails, false, nil.
- `confirm` with `/dev/null` (char device; skip if it is missing): prompt written, EOF error returned.
- `ask` inputs `y`, `YES\n`, ` yes \n` -> true; `n`, ``(empty line `\n`), `maybe\n` -> false; `y` without newline -> true; empty reader -> false plus error. Check the prompt text ends with `[y/N] `.

File `internal/setupcmd/createapp_test.go`:
- `TestOpenBrowser` success: fake opener on PATH receives the URL.
- `TestOpenBrowser` missing opener (empty PATH): returns a non-nil error.

Command: `go test ./internal/setupcmd/...` then `make lint test`. Use `t.Setenv` so these tests are not parallel. Fake scripts are `#!/bin/sh` with mode 0o755.

### Risk
Low. Test-only except one behaviour-preserving extraction in `confirm`. No protected paths, public interfaces, migrations or concurrency. Security note: the token must not appear in test logs or error text; the test asserts that.

### Size
S. Files: `internal/setupcmd/cmd.go`, `internal/setupcmd/cmd_test.go`, `internal/setupcmd/createapp_test.go`.
