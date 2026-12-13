# Plan for #877

## Implementation

### Steps

1. **New `internal/roles/scanners/lts/outdated.jq`** (shared, pure, valid on jq 1.6, same style as `eol.jq`: reuse its `clean` def, copied). Input: `$deps` slurpfile of normalized records `{ecosystem, dir, path, package, current, latest, major}` (`major` is true when the tool knows a newer major exists; false for Go). Output one finding per record, sorted by fingerprint: `fingerprint` = `outdated:<ecosystem>:<dir>:<package>`, `group` = `<ecosystem>:<dir>`, `title` = `<package> <current> → <latest> (<path>)`, `severity` = `medium` if `major` else `low` (never `high`), `files` = `[path]`, `body` with cleaned text in code spans (current, latest, a note when a constraint blocks the latest). Manifest dir is `.` for the repo root. Every string from the tool goes through `clean` and is length-capped.
2. **New `internal/roles/scanners/lts/gomod.jq`**: parses the concatenated `go list -json` stream (read with `jq -s`) into the normalized records. Keep when `.Update != null`, `.Indirect != true` and `.Main != true`; `current` = `.Version`, `latest` = `.Update.Version`; `major` false (`go list -u` only reports updates within the same major). Error on a record with no `.Path` or `.Version`. Use `-json` rather than `-f` so parsing needs no text splitting.
3. **`internal/roles/scanners/lts/scan`**:
   - Add a `gomod` list from `files.txt` (existing `find` already prunes `.git`, `vendor`, `node_modules`, `testdata` and sorts it). `need go` only when a `go.mod` exists (exit 2 if missing, as `yq` is handled today). Log `go version` to stderr.
   - New step after the EOL findings: for each `go.mod` dir run `( cd "$d" && GOFLAGS=-mod=mod GOMODCACHE=$tmp/gomod GOCACHE=$tmp/gocache GOTOOLCHAIN=local GOPROXY=${GOPROXY:-https://proxy.golang.org} GOSUMDB=sum.golang.org go list -u -m -json all > "$tmp/golist.N" 2> "$tmp/golist.err" ) || die "go list failed in $d: $(head -n 1 ...)"`. Use `-mod=mod` only as the issue prescribes; the worktree is read-only, so `go list` must not need to write `go.mod`/`go.sum` (verify this on a read-only tree; if it needs to write `go.sum`, copy only `go.mod` and `go.sum` into `$tmp/gomod-src/<n>/` and run there, and say so in the script comment). `go list` never runs project code. Set `GOFLAGS` so a hostile `go.mod` cannot select `-toolexec` etc.: do not inherit the caller's GOFLAGS. Drop `GOPRIVATE`/`GONOSUMDB` inheritance (public proxy only; a private module fails closed).
   - Feed each stream through `gomod.jq` (with `--arg dir`, `--arg path`), append to `$tmp/deps.jsonl`; then run `outdated.jq`; append to `$tmp/out.jsonl` before the final `cat`. All steps use `|| die`; nothing is printed until the end. Update the header comment (tools, network: proxy.golang.org and sum.golang.org, exit codes).
   - Keep EOL output order (eol findings, then outdated findings sorted by fingerprint).
4. **`internal/roles/scanners/lts/Dockerfile`**: no new tool (the base is the pinned golang image); update the header comment to say `go` comes from the base image and is used for `go list`. Add `ENV GOFLAGS=` nothing else.
5. **Tests in `internal/roles/lts_test.go`** (see Test plan) and fixtures under `internal/roles/testdata/lts/golist/` (new). Extend `newLtsEnv` with a fake `go` script on PATH that serves a fixture chosen by the module's directory name (or `GO_FAIL=1` to exit 1, `GO_BAD=1` for garbage), so no network is needed. The fake must also record the env it was called with so a test can assert `GOFLAGS`, `GOMODCACHE` and `GOCACHE` point inside the mktemp dir.
6. **`internal/roles/testdata/lts/CAPTURE.md`**: add a section for the `golist/` fixtures: hand-written in the documented `go list -u -m -json` shape (fields `Path`, `Version`, `Update{Path,Version}`, `Main`, `Indirect`), no network needed; a real capture (`go list -u -m -json all` in a small module) is optional.
7. **`docs/proposal.md`**: update the lts table row (line ~240: add the Go `go list` source, one finding per outdated direct module per manifest directory) and the lts scanner paragraph (~line 259): new fingerprint `outdated:go:<dir>:<module>`, group `go:<dir>`, severity low/medium never high, network to `proxy.golang.org` and `sum.golang.org`, fail-closed on `go list` failure, `go` required only when a `go.mod` exists. Do not edit `.ard/`.

### Network inputs
None. Fixtures are hand-written in the documented format and tests use a fake `go`.

### Test plan
Command: `make lint test` (targeted: `go test ./internal/roles/ -run Lts`).
- `TestLtsOutdatedGolden` (`lts_test.go`, runs `outdated.jq` and `gomod.jq` through `ltsJQ`):
  - direct update → one finding with fingerprint `outdated:go:.:github.com/x/y`, group `go:.`, title `github.com/x/y v1.2.0 → v1.3.1 (go.mod)`, severity `low`.
  - indirect module, main module, module with no `Update` → no findings.
  - `major: true` record → `medium`; no record ever yields `high`.
  - nested dir `svc/api` → fingerprint `outdated:go:svc/api:...`, title ends `(svc/api/go.mod)`.
  - versions absent from the fingerprint: same module, different latest → same fingerprint.
  - control characters and backticks in a module string are cleaned; record missing `Path` or `Version` → jq error.
  - `replace` to a local path (no `Update`) → ignored.
- `TestLtsScanHermetic` additions: repo with `go.mod` and fixture → exact set of findings alongside EOL findings; two `go.mod` dirs sorted, one failing → exit 1 and empty stdout; `GO_FAIL=1` → exit 1 empty stdout; `GO_BAD=1` (unparsable) → exit 1 empty stdout; `go` missing from PATH with a `go.mod` present → exit 2; no `go.mod` → `go` never needed and exit 0; `testdata/` and `vendor/` `go.mod` skipped; env assertions on cache dirs.
- Edge cases: empty `go list` output (no modules) → exit 0 with no outdated findings; a module path with `/v2` suffix is still a normal package name.

### Risk
Low to medium. Runs `go list` on repository-controlled `go.mod` files (a `replace` or `toolchain` line can trigger downloads), mitigated by `GOTOOLCHAIN=local`, no inherited `GOFLAGS`, a public proxy and no project code executed. Scanner output feeds autoclose, so fail-closed behaviour is the key point. Protected paths: none touched (`.ard/scanners/lts/` is a post-merge human copy; the proposal and built-in role are not protected). No public interface or migration changes.

### Size
L-ish, about 400 changed lines (M/L boundary): `internal/roles/scanners/lts/scan`, `internal/roles/scanners/lts/outdated.jq` (new), `internal/roles/scanners/lts/gomod.jq` (new), `internal/roles/scanners/lts/Dockerfile` (comment), `internal/roles/lts_test.go`, `internal/roles/testdata/lts/golist/*.json` (new), `internal/roles/testdata/lts/CAPTURE.md`, `docs/proposal.md`.
