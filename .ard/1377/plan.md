# Plan for #1377

## Implementation

### Steps
1. `internal/initcmd/plan.go`: add `actReplace action = "replace"` (new). Add `func ReplaceAllowed(p string) bool` (new): false for `.ard/config.yaml` and every `ContextPaths()` entry. Change `plan(existing, files, lock)` to `plan(existing, files, lock, replace map[string]bool)`; an edited file (the `default:` branch) whose path is in `replace` gets `Act = actReplace` (keep `Diff`). `changed()` also returns `actReplace` ops, so the file is written as the starter (data and exec bit).
2. `internal/initcmd/lock.go`: in `withLock`, treat `actReplace` like `actCreate`/`actUpdate` (set the hash of the starter data), so the lock hash matches the written file.
3. `internal/initcmd/initcmd.go`: add `Replace []string` to `prepIn`; `prepare` validates it (error naming the path when `!ReplaceAllowed`, or when the path is not a starter file, or is not edited on main: for the last case just ignore with a Note) and passes the set to `plan`. Update `printOps` (verb `replace`), `printLeftAlone` (skips replaced) and `run` to pass `o.Replace`. Add `Replace []string` to `cli.InitOpts` in `internal/cli/app.go`.
4. `internal/initcmd/body.go`: list replaced files in the PR body ("replaced edited files with the starter: ...") so the human reviewer sees them.
5. `internal/cli/cmd_init.go`: `cmd.Flags().StringArrayVar(&replace, "replace", nil, "replace this edited starter file with the starter (repeatable; needs --pr)")`. Error when `--replace` is used without `--pr`. Pass in `InitOpts`.
6. `internal/initcmd/upgrade.go`: add `Replace []string` to `UpgradeDeps` and pass it through `prepareUpgrade`. In `Preview`/`LeftFile` add `Locked bool` (true when `!ReplaceAllowed`) and `Preview.Replace []string` (replaced paths, so the count is known). `previewOf` fills them (`actReplace` goes in `Replace`, and not in `Left`). `Files()` stays the add/update count.
7. `internal/keymap/keymap.go`: add `sc(ScreenDashboard, "starter_toggle", "toggle an edited file in the starter update dialog between keep mine and replace with the starter", "space")`. Check the real key string bubbletea v2 gives for the space bar (`msg.String()`), and use it. Update the dashboard action count in `keymap_test.go` if one is asserted.
8. `internal/ui/starter.go`: `StarterFile` gets `Locked bool`; `StarterSource.StarterConfirm(ctx, replace []string)` takes the toggled paths; `starterDialog` gets `replace map[string]bool`. In `starterDialogKey` handle `m.act(keymap.ScreenDashboard, key) == "starter_toggle"` before the cancel fallthrough: ignore while `d.loading`, no files or a locked file (show "always yours" in the row), else flip. Render toggled rows as `warnStyle.Render("[replace] "+path)` and locked rows as `path (yours: not replaced by ard)`. Add the count line before the footer: `Apply: N files, replacing K edited files with the starter` (omit the replacing part when K is 0; N = update + create + K). Footer adds `{starter_toggle} replace`. Update `internal/servecmd/starterupdate.go` (`StarterPreview` maps `Locked`; `StarterConfirm` passes the paths to `UpgradeDeps.Replace`, logs `replaced`) and the `Left` comment text in `toUIPreview`. Fix the other `StarterSource` implementers/fakes in tests.
9. Docs, same PR: `docs/site/command-center.md` (Starter update bullet, around line 53), `docs/site/keys.md` (paragraph at line 41 and the key table near line 104, add `starter_toggle`), `docs/site/operations.md` (Upgrades: `--replace`, the config.yaml and context-doc exclusion, lock hash update).

### Network inputs
None.

### Test plan
Command: `make lint test`.
- `internal/initcmd/plan_test.go`: `TestPlanReplaceEdited` (edited file in `replace` -> `actReplace`, in `changed()`); `TestPlanReplaceNotEdited` (unchanged/update files unaffected); `TestPlanUntoggledEditedLeftAlone`; `TestReplaceAllowed` (config.yaml, PRODUCT/VISION/TECH_STACK false; scanner file true).
- `internal/initcmd/lock_test.go` or `plan_test.go`: `TestWithLockReplace` (hash equals the starter's hash).
- `internal/initcmd/initcmd_test.go` (GitHub fake plus file:// remote, like the existing tests): `--replace .ard/scanners/cve/scan` on a seeded edited file opens a PR where the file equals the starter and the lock hash matches; the other edited file is unchanged; `--replace .ard/config.yaml` and a context doc fail with a clear error and push nothing; dry-run records the commit, push and PR in the ledger.
- `internal/cli`: `--replace` is repeatable; without `--pr` it errors.
- `internal/ui/starter_test.go` golden tests: marked `[replace]` row, the locked row, the count line with 0 and 2 replaced; space toggles on and off; `enter` still shows the diff; the confirm sends the toggled paths.
- `internal/keymap/keymap_test.go`: `starter_toggle` resolves to the space key on the dashboard and can be remapped.
- `internal/servecmd/starterupdate_test.go`: the paths reach `UpgradeDeps.Replace`.
- Edge cases: toggled path that is no longer edited at confirm time; the same path twice; all files toggled with nothing else to update (must not report "nothing to propose").

### Risk
Medium. It overwrites a user-edited file, but only through the `ard-init` PR a human merges (invariant 3), and the opt-in is explicit per file. The `StarterSource` interface changes (internal). config.yaml and the context docs must stay excluded in both the UI and the library, so the guard sits in `initcmd`, not only in the UI. `.ard/config.yaml` is in the starter file set, so test the exclusion carefully. No protected paths are changed: `.github/` and CODEOWNERS are untouched; `.ard/` is currently unprotected per config.yaml, and the worker edits no `.ard/` file. No migrations or concurrency changes beyond the existing `running` guard.

### Size
L (about 500 to 800 changed lines, including tests and docs). Files: internal/initcmd/{plan,lock,initcmd,upgrade,body}.go and their tests, internal/cli/{app,cmd_init}.go (+tests), internal/keymap/keymap.go (+test), internal/ui/starter.go (+test, goldens), internal/servecmd/starterupdate.go (+test), docs/site/{command-center,keys,operations}.md.
