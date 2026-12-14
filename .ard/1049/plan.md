# Plan for #1049

## Implementation

The work splits naturally into A (role image build check) and B (scanner failure visibility). They share no code. A is size S and B is size L. The steps put A first, so the worker can land A alone if the change grows.

### Steps

Part A: build check

1. `internal/roles/dockerbuild_test.go` (new, `//go:build dockerbuild`, package `roles`). Add `TestDockerBuildRoles`.
   - Skip with `t.Skip` when `exec.LookPath("docker")` fails or `docker info` fails. Reuse the existing `dockerOut(t, timeout, args...)` helper from `internal/roles/cve_docker_integration_test.go`. That file is tagged `integration`, so the new file needs its own small helper, named `buildOut`, to avoid a dependency between tags.
   - Collect directories holding a `Dockerfile`: `scanners/*`, `reviewers/*`, `triage/*` and `workers/*` under `internal/roles/` (the test's working directory), plus `../../.ard/{scanners,triage,workers,reviewers}/*` (this repo's own roles). Skip a missing glob base.
   - Run one subtest per directory (`t.Run(rel, ...)`). Each runs `docker build -q -t ard-rolecheck:<sanitised-name> <dir>` with a 20 minute timeout and no `--no-cache`, so the build cache is used. On failure it calls `t.Fatalf` with the stderr tail.
   - Leave the images in place so the cache stays warm. Do not remove them.
   - A role that builds `FROM ard-agent:dev` would fail with a missing base image. Check the Dockerfiles for such a `FROM` line. If one exists, skip it with a message pointing at `make agent-image`.
2. `Makefile`: add `roles-build` to `.PHONY`. Add the target `roles-build: go test -tags dockerbuild -run TestDockerBuildRoles -count=1 -timeout 60m ./internal/roles/`. Add a comment in the style of the neighbouring targets: needs Docker, not part of `make test`.
3. `CLAUDE.md` is protected and stays unchanged. Mention the target in `.ard/TECH_STACK.md` only if a human asks. Do not edit it.

Part B: scanner failure visibility

4. `internal/scanner/failing.go` (new). Per-scanner state is kept in the existing scanner meta store (`Store.Meta` and `Store.SetMeta`), so no migration is needed.
   - Keys: `fail_count`, `fail_reported` (set once the warning is logged), `last_ok` (unix seconds) and `last_error` (first line, at most 200 characters, control characters stripped).
   - Define `const FailingThreshold = 2`.
   - Define `func (p *Pipeline) trackFailure(ctx, store Store, role config.Role, res RunResult, runErr error)`. Count `OutcomeError` as a failure. Decide whether `OutcomeScanFailed` and `OutcomeTimeout` also count; this is the one design call in this plan. The issue says "`outcome=error`", and `classOf` in `streak.go` already treats the other two as streaks. Recommended: count only `OutcomeError`, as the issue says.
   - On `OutcomeOK`, reset `fail_count` to 0, set `last_ok`, and clear `fail_reported`. If `fail_reported` was set, log `scanner.recovered` at Info.
   - On a failure, increment `fail_count` and store `last_error`. When the count first reaches `FailingThreshold` and `fail_reported` is unset, log `scanner.failing` at Warn with `scanner`, `consecutive` and `error`, then set `fail_reported`.
   - Other outcomes (skipped, paused, no_slot, limited) leave the counter unchanged. Read and write errors are logged and never returned, as in `noteRun`.
   - Never create a GitHub issue. `streak.go` posts to the status issue today. Leave it as it is.
5. `internal/scanner/pipeline.go`: `record(outcome)` (around line 185) has no error in scope. Add an `runErr error` variable in `Run`. Set it at the `default:` branch near line 324 (`scanner %s: scan: %w`) and at the other `record(OutcomeError)` sites, then pass it to `trackFailure` from `record`, next to `p.noteRun`. The first-line extraction comes from `runErr.Error()`. Redact it with the existing `logredact.go` helper, if it fits.
6. `internal/scanner/loop.go`: `runBuiltin` records its own run and bypasses `record`. Call the same tracker there (`OutcomeError` when `rerr != nil`), so built-in scanners behave the same.
7. `internal/snapshot/snapshot.go`: extend `ScannerView` (line 202) with `Failing int`, `LastOK time.Time`, `LastError string` and `NeverOK bool`. Add a source, `ScannerHealth func(ctx, name) (Health, bool)`, next to `ScannerLast`. Fill it in the scanner loop at line 477. In `internal/servecmd/snapshot.go` (the `ScannerLast` closure, line 58) read the meta keys from `db`.
   - `NeverOK` is true when `last_ok` is absent. A scanner that has never succeeded on its current role files says so; role-file change detection is not tracked, so "never succeeded" means no recorded success since the database was created.
8. `internal/ui/dashboard.go`: `scannerRow` (line 704) appends a failing marker, for example `fail×3`, to the row when `Failing > 0`. Widen `scannerLayout` only if the golden shows truncation. Add one dashboard warning line, in the existing warnings or errors area, for the first scanner with `Failing >= FailingThreshold`: `scanner <name> failing (<n> runs)`. It disappears when the field clears. Use `Clean()` on all names and errors, which are untrusted.
9. `internal/ui/scannerpage.go`: extend `ScannerFacts` (line 27) with `Failing int`, `LastOK time.Time`, `LastError string` and `NeverOK bool`. Render them in `scannerFactLines` (line 384): state `error`, `N consecutive failures`, `last ok <dur> ago` or `never succeeded`, and the first line of the error. Fill them in `internal/servecmd/scannerinfo.go`.
10. Docs, in the same PR:
    - `docs/proposal.md`, Scanners section: add a paragraph on the per-scanner consecutive-error count, the `scanner.failing` and `scanner.recovered` events, the threshold of 2 and the fact that no issue is opened.
    - `docs/site/command-center.md` and `docs/site/command-center/issue-and-job-pages.md`: the failing marker, the scanner page lines and the dashboard warning.
    - `docs/site/troubleshooting.md` and `docs/site/operations.md`: add a line on the two log events.
    - `docs/site/roles/scanners.md`: mention `make roles-build` for role authors.
    - `docs/layout.md`: add a line on the new files if the layout file lists them.
    - Run `go test ./internal/docscheck/...`.

### Network inputs

None.

### Test plan

Run `make lint test`. Update the golden files with the repository's existing flag, if there is one, and review the diffs.

- `internal/scanner/failing_test.go` (table-driven, using the fake Store from `harness_test.go`; no network):
  - Error, error: counts 1 then 2. `scanner.failing` is logged once, at the second run. A third error logs nothing more.
  - Error, ok: `scanner.recovered` is logged, the count is 0 and `last_ok` is set.
  - Error, skipped, error: the counter is unchanged by the skipped run, so the count is 2.
  - Ok, ok: nothing is logged.
  - Multi-line error: only the first line is stored, capped at 200 characters.
  - Two scanners: counts are independent.
  - Store read failure: logged, no panic, the run result is unchanged.
  - Daily scanner failing once a day: the counter builds across ticks (a regression test for the issue).
  - Failure with a threshold of 2 and no GitHub effect calls (assert the fake Effects saw none).
- `internal/scanner/pipeline_test.go`: a `prepare scan` error from the fake Engine leads to `OutcomeError`, count 1 and the stored first line.
- `internal/ui/dashboard_test.go` and goldens: a failing scanner row, the warning line at count 2, no warning at count 1, the warning gone after recovery, and a `never succeeded` case. Cover widths 80x24 and 120x40 (add `dashboard-scanner-failing-*.golden`).
- `internal/ui/scannerpage_test.go` and goldens: failing facts, never-succeeded facts, hostile text in `LastError` (escape sequences and a newline), all sanitised.
- `internal/servecmd`: the snapshot source reads the meta keys; a missing key gives zero values.
- `internal/roles/dockerbuild_test.go`: `make roles-build` is the test. Without Docker it skips. It is not part of `make test`. The only automated check that it compiles is `go vet -tags dockerbuild ./internal/roles/`.
- Edge cases: scanner removed from config (no view); an `every: 1d` scanner; the failure counter surviving a controller restart (it is stored in the database).

### Risk

Medium. Part A is low: a tagged test and a Makefile target. Part B touches the scanner run path, `record` in `pipeline.go`, where an error in the tracker must never change a run's result. The tracker logs its own errors and returns nothing. The change also touches the snapshot and UI golden files, and `ScannerFacts` and `ScannerView` are shared by tests across `internal/ui`. No protected path in `merge.protected_paths` is touched. No migration. Role text and error strings are untrusted and go through `Clean`.

### Size

L (roughly 600 to 900 changed lines, goldens included; under the worker's block limit). Files touched:

- New: `internal/roles/dockerbuild_test.go`, `internal/scanner/failing.go`, `internal/scanner/failing_test.go`, new golden files under `internal/ui/testdata`.
- Edited: `Makefile`, `internal/scanner/pipeline.go`, `internal/scanner/loop.go`, `internal/snapshot/snapshot.go`, `internal/servecmd/snapshot.go`, `internal/servecmd/scannerinfo.go`, `internal/ui/dashboard.go`, `internal/ui/scannerpage.go`, their tests, and the docs listed in step 10.

A human must wire `make roles-build` into a CI job. The `.github/` and Jenkinsfile paths are protected, so the PR description should name the job.
