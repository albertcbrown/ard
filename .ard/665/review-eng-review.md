---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/servecmd/uilog.go"
    line: 132
    severity: info
    message: |
      redirectStderr swaps only the os.Stderr variable, not fd 2. Code that writes to the
      os.Stderr value is captured, and runtime panic traces still reach the terminal. A child
      process that inherits fd 2 would not be captured. This is a deliberate choice and is documented.
---
The change moves UI-mode detection and serve.log opening ahead of build. It passes the tee'd logger and stderr to build, sets the slog default, and redirects os.Stderr, all restored on exit. This matches the issue's acceptance criteria, and the new tests cover each one.

## Checks
- Lint: `make lint` printed only a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, which this change does not touch. No findings on the changed files.
- Tests: `go test -race ./internal/servecmd/` passes. Coverage is 82.5% for the package, 82.9% for serveLoops and 93.8% for redirectStderr.
- The tests cover the forced-UI case (no terminal writes, effects in serve.log and in Snapshot.Events, nil-logger component captured), startup error restore, `--no-ui` unchanged, and redirectStderr itself.
