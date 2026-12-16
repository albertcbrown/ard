# Plan for #1228

## Implementation

### Steps
1. `internal/roles/scanners/cve/scan` (existing): after the `tmp` setup and before step 1 (osv-scanner), add an "excluded directories" block that builds `$tmp/excl.txt` (one `./dir` per line, `LC_ALL=C sort -u`) and logs one stderr line per entry:
   - `./.ard` with reason `.ard`; `./.worktrees` and `./.claude/worktrees` with reason `worktrees` (always, whether or not they exist);
   - nested checkouts: `find . -path ./.git -prune -o \( -name .git \) -mindepth 2 -print` style detection of every directory below the root holding a `.git` file or directory (skip the root's own `.git`; prune `vendor`, `node_modules`, `testdata`, and the already-excluded dirs while walking; do not descend into a found checkout), reason `nested checkout`. Use only POSIX `find` options (no `-mindepth`; test `-name .git ! -path ./.git`).
   - log format: `cve: skipping <dir> (.ard)` / `(worktrees)` / `(nested checkout)`, `<dir>` without the leading `./`.
   Reason: issue items 1-3 and 6. Exclusion list is computed at run time and must fail closed (`|| die "find failed"`).
2. Same file, osv-scanner call: build the argument list from `$tmp/excl.txt` with `set --` (POSIX, no arrays), appending `--x-exclude "<dir>"` per line, and pass them to `osv-scanner scan source --recursive ... "$@" .`. The pinned version in `internal/roles/scanners/cve/Dockerfile` is `OSV_SCANNER_VERSION=v2.7.1`, which per the issue supports `--x-exclude`; the worker confirms against the v2.7.1 release notes/`--help` (network is available to the worker) and if not supported uses the flag that version supports and notes it in the PR. Check that osv-scanner resolves the value relative to the scan root (a `./dir` or `dir` form); use whichever form the shim test and the docs confirm.
3. Same file, go.mod discovery: replace the `find . \( -name .git -o -name vendor ... \) -prune -o -name go.mod` with a `find` that also prunes each excluded dir, built with `-path "./<dir>" -prune -o` terms from `$tmp/excl.txt` (build the expression via `set --` again, so dir names with spaces are safe). Alternatively filter `mods.raw` by prefix, but pruning is what the issue asks for.
4. Same file: update the header comment (Contract/stderr lines and a new "Excluded" paragraph) to say `.ard/`, `.worktrees/`, `.claude/worktrees/` and nested git checkouts are skipped by both tools, and that stderr has one skip line each.
5. `internal/roles/scanners/lint/scan` (the `prune=` variable, used by both `find` calls) and `internal/roles/scanners/missing-tests/scan` (line ~58) and `internal/roles/scanners/lts/scan` (line ~112): the same finds share the same defect. Apply the same exclusions with the same snippet (small: copy the block and extend the prune expression; keep each script self-contained, since they are run from a role directory). If the worker finds any of them needs more than about 30 changed lines each, leave it and list it as a follow-up in the PR. `trufflehog` and `trufflehog-history` are not changed: their human-owned `exclude-paths` file is the mechanism, deliberately scans `.ard/` plans, and a nested checkout's `.git` is already dropped by the `^\.git` rule only at the root; list the nested-checkout gap as a follow-up.
6. `internal/roles/cve_test.go` (existing, helpers `setup`, `e.write`, `e.run`, `e.calls`, `bothToolsRepo`): add tests (see Test plan). Reuse `osvShim`, which logs its arguments into `SHIM_LOG`.
7. `docs/proposal.md`, "The cve scanner" paragraph (line ~253): replace "Manifests under `testdata/`, `vendor/` and `node_modules/` are skipped." with the same plus ".ard/, .worktrees/, .claude/worktrees/ and any nested git checkout are skipped by both tools, one stderr line per directory". Mention the same for lint, lts and missing-tests if step 5 lands (grep the proposal for their paragraphs).
8. Do not touch `.ard/scanners/` (human-owned). The PR description says a maintainer must copy the new `scan` scripts there (cve, and any of lint/lts/missing-tests changed).

### Network inputs
None. (The worker may read the osv-scanner v2.7.1 release notes to confirm `--x-exclude`, but no file lands in the repository.)

### Test plan
Command: `go test ./internal/roles/...` (or `make test`); `make lint test` before commit.
- `TestScanExcludesArdAndNestedCheckouts` in `internal/roles/cve_test.go`: fixture written with `e.write`: root `go.mod`, `.ard/x/go.mod`, `.worktrees/w/go.mod`, `.claude/worktrees/w/go.mod`, `sub/.git` (a file containing `gitdir: ...`) and `sub/go.mod`. Expect exit 0; `e.calls` shows exactly one `govulncheck` call (the root module); the osv-scanner call carries `--x-exclude` for `.ard`, `.worktrees`, `.claude/worktrees` and `sub`; stderr has `cve: skipping .ard (.ard)`, `cve: skipping .worktrees (worktrees)`, `cve: skipping .claude/worktrees (worktrees)`, `cve: skipping sub (nested checkout)`.
- Nested checkout with a `.git` directory (not file) is also skipped.
- Directory names with a space (`my sub/.git`) do not break the exclusion argument list.
- No exclusions needed (plain repo): osv-scanner still runs, only the three fixed names are passed and logged; existing tests (`TestScanSuccessMatchesGolden`, `TestScanSkipsTestdataModulesAndNoGovulncheck`) keep passing, adjusting any that compare osv argument lines exactly.
- A root-level `.git` is never listed as a nested checkout.
- Failure: a `find` failure still exits 1 with nothing on stdout (follow `TestScanFailures`).
- Equivalent small cases for lint, lts and missing-tests if step 5 is done (`lint_scan_test.go`, `lts_test.go`, `missing_tests_test.go`): a `go.mod` under `.ard/`, `.worktrees/` or a nested checkout is not visited.
- Manual, if tools are installed: run the starter `scan` from the repo root and confirm no finding path begins with `.ard/`, `.worktrees/` or `.claude/worktrees/` (the integration test `TestIntegrationScansRepoClean` in `cve_integration_test.go` covers the real-tool path and is behind its own gating).

### Risk
Low to medium. Shell-only change in starter role scripts; no Go production code, no migrations. The scripts are fail-closed scanners whose output feeds issue filing, so a wrong exclusion silently hides findings (a nested checkout that is really part of the repo, e.g. a submodule with `.git` file, is skipped: this is the intended behaviour but should be documented). The flag name depends on the pinned osv-scanner version. `.ard/scanners/` is a protected path and is not changed.

### Size
M to L (about 150 to 300 changed lines if lint, lts and missing-tests are included; M if cve only). Files: `internal/roles/scanners/cve/scan`, `internal/roles/scanners/lint/scan`, `internal/roles/scanners/lts/scan`, `internal/roles/scanners/missing-tests/scan`, `internal/roles/cve_test.go`, `internal/roles/lint_scan_test.go`, `internal/roles/lts_test.go`, `internal/roles/missing_tests_test.go`, `docs/proposal.md`.
