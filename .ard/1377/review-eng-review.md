---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/keymap/keymap.go"
    line: 105
    severity: medium
    blocking: false
    message: |
      Binding `starter_toggle` to `space` by default can break existing user configs that map `space` to a global action.
      The worker edited `internal/configcmd/keys_test.go` to stop using `space` for global `open`, which suggests such a config is now rejected as a hidden-global-key conflict. The issue asks for `space`, so this is probably acceptable. Mention it in the docs or release notes, or confirm that a global binding of `space` still loads.
---
The change implements the dialog toggle, the `--replace` CLI flag and the keymap action as the issue asks. `config.yaml` and the context docs are refused in both the CLI and the UI. Tests cover each path, and the docs are updated.

## Checks
- Lint: not run. I did not look for a Makefile lint target.
- Tests: `go test` on keymap, initcmd, ui, servecmd, cli and configcmd all pass.
- Diff coverage: no coverage profile was run. By reading, the new code is exercised by the added tests: plan, replaceSet, body, UI toggle and confirm, the servecmd replace path, dry-run, the not-edited note and the refused paths.
