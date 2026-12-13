---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/config/keyboard.go"
    line: 61
    severity: low
    message: |
      loadLocalKeyboard treats every Lstat error as "file missing" and returns no error.
      A permission error on the local file would silently drop the user's key map. Consider
      returning an error unless errors.Is(err, fs.ErrNotExist).
  - file: "internal/servecmd/serve.go"
    line: 282
    severity: info
    message: |
      LocalDir: root is the wiring that makes ard serve read the local file. It is covered
      only through configsrc tests, not a servecmd test. No action required.
---
The change follows plan.md: the keyboard block is parsed and validated, the local file is keyboard-only and merged per action, and it is never added to snapshots. Both guards reject it, `ard init` gitignores it, and tests for all of this pass. Approved. The only finding is a low one.

## Checks
- Lint: the repo's `make lint` is `go vet ./...` plus `gofmt -l .`. I ran vet on the changed packages and gofmt on `internal`. Both are clean, apart from a gofmt parse error in a testdata fixture the change did not touch. `golangci-lint` reports 20 issues, all in lines the change did not add.
- Tests: `go test` passes for config, configsrc, committer, initcmd, configcmd, keymap, worker and servecmd.
- Diff coverage: not measured with a profile. The new code has table tests for errors, merge cases, symlink refusal, the guards and the init `.gitignore` cases.
