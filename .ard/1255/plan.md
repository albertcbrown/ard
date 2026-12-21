# Plan for #1255

## Implementation

Maintainer decision (issue comment): for a tree without `go.mod`, the Go-only roles (`scanners/lint`, `scanners/missing-tests`, `scanners/docs`) are not written at all. Role discovery is by directory (`discover` in `internal/config/load.go`), so skipping the directory is what stops the scanner; `overrides:` entries for a role that has no directory must be absent from the rendered `config.yaml`, so they are written as comments with the reason.

### Steps

1. New `internal/initcmd/detect.go`:
   - `type Detected struct { Tests string; Found string; HasGoMod bool }` and `func detect(tree fs.FS) Detected`. `tree` is the repo root (not `.ard/`). Check marker files at the root only, first match wins, in the issue's order:
     - `Makefile` with a `^test:` line: `make test`, plus `make lint test` when a `^lint:` line exists (cap the read at 1 MiB; no executing make);
     - `go.mod`: `go vet ./... && go test ./...`;
     - `package.json` whose JSON has `scripts.test` (use `encoding/json`): `npm test`;
     - `pyproject.toml`, `setup.cfg` or `pytest.ini`: `python -m pytest`;
     - `Cargo.toml`: `cargo test`;
     - none: `Tests: "make test"`, `Found: ""`.
   - `HasGoMod` is true only for a `go.mod` at the repository root (same in local and `--pr` modes; see step 4). No directory walk.
   - `var goOnlyRoles = []string{"scanners/lint","scanners/missing-tests","scanners/docs"}`.
2. `internal/roles/config.yaml`: replace the `tests:` value (now line 83) with a placeholder token, e.g. `tests: @@TESTS@@`, and wrap the three Go-only override lines (50, 52, 54) with `@@GOONLY:<role>@@` markers is too fragile; instead keep those lines intact and have the renderer comment them out by exact-prefix match on `  scanners/<role>:`. Check that `internal/roles` tests and `internal/config` tests that load this file directly (`roles_test.go`, `display_config_test.go`, anything using `roles.FS` "config.yaml") still pass: either point them at the rendered default (`render(d)` with a Go tree) or keep the placeholder valid YAML (`tests: make lint test` is the literal default, and the renderer replaces exactly that substring `tests: make lint test,` on the `workers/engineer` line). Prefer the substring replacement: no template change and the embedded file stays loadable.
3. `internal/initcmd/plan.go`:
   - Change `starter()` to `starter(d Detected, skip []string, carry carryOver) ([]committer.InitFile, error)` (or add `render`): after the walk, drop files under `.ard/<skipped role>/` and rewrite `.ard/config.yaml` through new `renderConfig(data []byte, tests string, skip []string, reason string) []byte`. For each skipped role it turns the `  scanners/<role>:` override line into `  # scanners/<role>: skipped by ard init: no go.mod found (Go-only scanner); ...` followed by the original line commented out. For the tests value: replace `tests: make lint test,` with `tests: <cmd>,`; when nothing was detected also insert the line `  # ard init could not detect a test command; set one` above the `workers/engineer` line. Quote the value in YAML flow style only as needed (`&&` is fine in a plain scalar inside `{}`? it is, but check with `yaml.v3`; otherwise wrap in double quotes), and add a test that the rendered file parses.
   - Re-run rule: compute detection only when `.ard/config.yaml` is absent from `existing`. When it exists, do not detect: read the `tests:` value of the `workers/engineer` line from the existing file (small parse via `yaml.v3` into `overrides`, then re-render with that exact value) and set `skip` to the Go-only roles whose `.ard/<role>/` directory is absent from `existing` and for which the tree has no `go.mod`. This keeps `plan()`'s existing hash-equals-lock "update" from rewriting an unedited rendered file, so `tests:` never changes. An edited `config.yaml` stays `actEdited` through the existing lock logic in `plan()` and `internal/initcmd/lock.go`; no second mechanism.
   - `plan()` already puts lock entries for files the starter no longer ships in `Dropped`. A role skipped only because of the tree is not "dropped", so pass `skip` into `plan` (or filter in the caller) and leave those lock entries out of `Dropped` only if the directory is absent from `existing`; if the directory exists on main it keeps its current behaviour (left in place, listed).
4. Detection input. `internal/initcmd/local.go`: `runLocal` builds `tree := os.DirFS(root)` and calls `detect(tree)`. `internal/initcmd/initcmd.go`: `run` exports from `base` only `config.SourcePaths()`, context docs, lock and `.gitignore`; extend the `ExportPaths` list with the markers `Makefile go.mod package.json pyproject.toml setup.cfg pytest.ini Cargo.toml`. `ExportPaths` of a path missing at that commit must be accepted (check `internal/gitx/local.go:500` and `export_test.go`; if a missing path errors, filter with `git ls-tree` first, a new small helper in `gitx`). Nested `go.mod` cannot be found from that snapshot; for `--pr` use `git ls-tree -r --name-only base` via a new `gitx` method `HasFile(ctx, dir, sha, glob)`/`ListTree` instead, or document that `--pr` looks only at a root `go.mod` and say so in the summary (choose the smaller: root-only for both modes keeps behaviour identical; do that, and make `detect` root-only for `go.mod` too). `git ls-tree` with a path absent at that commit returns nothing and no error (`exportPaths` in `internal/gitx/local.go:511`), so absent markers are tolerated; confirm with a test.
5. Output. New `printDetected(e *cli.Env, d Detected, skipped []string, existingConfig bool)` in `initcmd.go`, called from both `runLocal` (before `printOps`) and `run` (before `printOps`, also in the "nothing to propose" path), so `--dry-run` shows it. Lines (stdout):
   - `detected: tests = <cmd> (from <marker>)`; none: `warning: could not detect a test command; tests is "make test", set workers/engineer tests in .ard/config.yaml`;
   - for each skipped role `skipped scanners/lint: no go.mod found (Go-only scanner)`;
   - when `config.yaml` exists: `.ard/config.yaml exists: tests left unchanged`.
   Add the skipped list and the tests value to `initBody` in `internal/initcmd/body.go` (PR body).
6. Docs, same PR: `docs/proposal.md` (the `**ard init creates and upgrades .ard/**` paragraph under Configuration: detection table, skipped Go-only roles for a tree without `go.mod`, the re-run rule, and the sentence "When the lint scanner is among the files..." stays); `docs/site/getting-started.md` (tell the user what init detected and to check `tests` in `.ard/config.yaml`); `docs/runbooks/onboard-repo.md` (a step to verify the detected `tests:` value and that Go-only scanners were skipped). Run `go test ./internal/docscheck/...` since it checks docs against code.

### Network inputs

None.

### Test plan

Command: `make lint test`.
- `internal/initcmd/detect_test.go`, `TestDetect` (table, fixture `fstest.MapFS` per case): Makefile with `test` only -> `make test`; Makefile with `lint` and `test` -> `make lint test`; Makefile without `test` target and no other marker -> not detected; `go.mod` -> `go vet ./... && go test ./...`; `package.json` with `scripts.test` -> `npm test`; `package.json` without it -> not detected; `pyproject.toml`, `setup.cfg`, `pytest.ini` -> `python -m pytest`; `Cargo.toml` -> `cargo test`; empty tree -> `make test`, `Found == ""`; Makefile plus go.mod -> Makefile wins; malformed `package.json` -> not detected, no error.
- `internal/initcmd/plan_test.go`: rendered config for each case parses with `config.LoadFS` (merged with the starter roles) and `workers/engineer` `Tests` equals the value; a tree without `go.mod` has no `.ard/scanners/{lint,missing-tests,docs}/` files, has the three overrides commented with the reason, and still loads; with `go.mod` all three are present.
- Re-run: `config.yaml` present, unedited (hash equals lock) in a tree whose detection would now differ -> `tests:` unchanged and no update op; `config.yaml` edited -> `actEdited`, file untouched; `Dropped` does not list skipped roles.
- `initcmd_test.go` / `local_test.go`: local mode and `--pr` mode (fake + file:// remote) with a Python tree; `--dry-run` output contains the `detected:` and `skipped` lines and nothing is written; nothing detected prints the warning and `config.yaml` contains the `# ard init could not detect a test command; set one` comment.
- `internal/gitx` export test if a helper is added; `internal/roles` tests still pass.
- Failure: unreadable marker file or oversized Makefile is treated as not detected, not an error.

### Risk

Medium. `ard init` writes the starter that every adopter runs. Changes to the starter embedding (`starter()` signature) touch local and `--pr` paths, the lock and drop logic. Public interface: new init output lines. No change to config schema, migrations, concurrency or secrets. `.ard/config.yaml` in this repository is not touched; only the embedded starter under `internal/roles/` and `internal/initcmd/`, which are not in `merge.protected_paths`. Docs under `docs/` are plain files.

### Size

L (roughly 500-800 changed lines including tests and docs). Files: `internal/initcmd/detect.go` (new), `detect_test.go` (new), `plan.go`, `plan_test.go`, `initcmd.go`, `initcmd_test.go`, `local.go`, `local_test.go`, `body.go`, possibly `internal/gitx/local.go`, `docs/proposal.md`, `docs/site/getting-started.md`, `docs/runbooks/onboard-repo.md`.
