# Plan for #880

## Implementation

### Steps
All paths are under `internal/roles/` unless stated. Nothing under `.ard/` changes. No new tool: the scanner parses `Gemfile.lock` as text and asks rubygems.org with the existing `curl`. `bundle outdated` is not used, because it evaluates the `Gemfile` as Ruby code from the repo.

1. **New `scanners/lts/gemlock.jq`** (new). Run: `jq -c -n --arg dir D --arg path D/Gemfile.lock --rawfile text Gemfile.lock -f gemlock.jq`. Pure, valid on jq 1.6. It splits the lockfile text into sections (a line with no indent is a section name).
   - Direct gems = names in `DEPENDENCIES` (lines `  name (constraint)`, `  name`, `  name!`).
   - Current version = the `    name (x.y.z)` line under `specs:` in a `GEM` section, with any platform suffix removed (`1.16.0-x86_64-linux` → `1.16.0`).
   - Names listed in a `GIT` or `PATH` section, or ending in `!` in `DEPENDENCIES`, are emitted as `{skip: "<path>: <gem> comes from a git/path source"}`.
   - Any `GEM` `remote:` other than `https://rubygems.org/` → `error("lts: <path> uses private gem source <remote>")` (fail closed).
   - A direct gem with no spec line → error.
   - Output: `{ecosystem:"gem", dir, path, package, current, constraint}` per direct gem. `rails` is just a gem.
2. **New `scanners/lts/rubygems.jq`** (new). Run: `jq -c -n --slurpfile gems gems.jsonl --slurpfile latest latest.json -f rubygems.jq`. `$latest` is an object of name → `latest.json` response. For each gem:
   - Error unless `.version` is a string matching `^[0-9]+(\.[0-9A-Za-z]+)*$`.
   - Skip when latest equals current or is lower than current, comparing dotted segments numerically. rubygems `latest.json` is already the newest non-prerelease.
   - `major` = first numeric segment of latest > that of current.
   - `blocked` = the constraint is `= v` or `~> v` and latest does not satisfy it. For `~> a.b.c` the rule is same `a.b` and ≥; for `~> a.b` it is same `a`. Other operators give false.
   - Emit records in the shape `outdated.jq` takes (`{ecosystem, dir, path, package, current, latest, major, blocked}`).
   - `outdated.jq` stays unchanged and produces the fingerprint `outdated:gem:<dir>:<gem>`, group `gem:<dir>`, the `<gem> <cur> → <lat> (<dir>/Gemfile.lock)` title and the severity.
3. **`scanners/lts/scan`**:
   - Add `-o -name Gemfile.lock` to the `find` (it already prunes `vendor`, `node_modules`, `testdata` and `.git`).
   - In the manifest loop, `Gemfile.lock) continue ;;` so it is not read as a Dockerfile.
   - A `Gemfile` with no `Gemfile.lock` beside it prints `lts: <dir>/Gemfile: no Gemfile.lock, skipped` on stderr and is not a failure. To see Gemfiles, also list `-name Gemfile` in the find, with the same `continue` in the loop.
   - After the Go block (section 6), add a section 7 that does the following:
     - Per `Gemfile.lock`, run `gemlock.jq`. `skip` records go to stderr as `lts: ...`; gem records go to `$tmp/gems.jsonl`.
     - For each distinct gem name, validate it against `^[A-Za-z0-9._-]+$` (else `die`). Then run `curl --proto =https --tlsv1.2 -sS --max-time 30 --retry 2 --max-filesize 1M -A ard-lts-scanner -o $tmp/rubygems/<name>.json -w '%{http_code}' https://rubygems.org/api/v1/versions/<name>/latest.json`. Any curl failure or a non-200 status is `die`, which fails closed (the `curl` need is already declared).
     - Merge the responses into one object with `jq -n 'reduce ($ARGS.positional...)'`, or by slurping `{name, body}` lines. Run `rubygems.jq` and append its output to `$tmp/deps.jsonl` **before** the existing single `outdated.jq` call, so that call is moved after section 7.
   - Update the header comment: Gemfile.lock parsing, the network line adds `rubygems.org`, and the repo's Gemfile is never evaluated.
4. **`scanners/lts/Dockerfile`**: comment only (the Ruby check uses `curl` and `jq`, no new tool, no `bundle`). No pin change.
5. **Fixtures** (`testdata/lts/`):
   - New `gems/rails_app/Gemfile.lock`: a realistic Rails app lockfile. It has `rails`, `pg`, `puma`, `bootsnap` and `rspec-rails` under `DEPENDENCIES`, many transitive specs (`actionpack`, `nokogiri` with a platform suffix, and so on), one `GIT` gem (`internal_lib!`) and one `PATH` gem.
   - New `rubygems/<gem>.json` for each direct gem and for one transitive gem that must NOT be queried. Responses are recorded (see Network inputs).
   - Extend `CAPTURE.md` with a rubygems section: date, URL pattern, the response shape `{"version":"x.y.z"}`, and that the fixtures are stored as `jq .` output.
   - Extend `regen.sh` (or a new `gems/regen.sh`) with the rubygems captures.
6. **`lts_test.go`**:
   - Make the fake `curl` in `newLtsEnv` route `https://rubygems.org/api/v1/versions/<g>/latest.json` to `testdata/lts/rubygems/<g>.json`. Take `<g>` from the URL's second-to-last segment; `CURL_404` and `CURL_FAIL` keep working.
   - Log each requested URL to `$CURL_LOG` when set, so a test can assert that only the explicit gems were queried.
   - Add `TestLtsGemlockGolden`, `TestLtsRubygemsGolden` and a `rails app` subtest in `TestLtsScanHermetic`.
7. **`docs/proposal.md`**:
   - Scanner table row (line ~240): add "`Gemfile.lock` + rubygems.org latest API for outdated gems".
   - lts paragraph (line ~259): after the Go text, add Ruby. The lockfile's `DEPENDENCIES` give the direct gems and `specs` the current versions; `GIT`/`PATH` gems are skipped with a stderr line; the `Gemfile` is never run, nor is `bundle`; one `latest.json` request per distinct direct gem; severity `medium` on a new major; no lockfile → stderr skip; any registry failure or a private source fails closed.

### Network inputs
Each response is public JSON with no publisher checksum file, so the verification source is "none published". The worker reviews each diff by hand, and the response shape is checked by `rubygems.jq` tests. Provider: the worker (engineer has `network: true`). The worker records these on the day of work, pins the date in `CAPTURE.md`, and stores each as `jq .` output.
- `https://rubygems.org/api/v1/versions/rails/latest.json` → `internal/roles/testdata/lts/rubygems/rails.json`
- `https://rubygems.org/api/v1/versions/pg/latest.json` → `internal/roles/testdata/lts/rubygems/pg.json`
- `https://rubygems.org/api/v1/versions/puma/latest.json` → `internal/roles/testdata/lts/rubygems/puma.json`
- `https://rubygems.org/api/v1/versions/bootsnap/latest.json` → `internal/roles/testdata/lts/rubygems/bootsnap.json`
- `https://rubygems.org/api/v1/versions/rspec-rails/latest.json` → `internal/roles/testdata/lts/rubygems/rspec-rails.json`

The lockfile's current versions are chosen by hand so there is a mix: one new-major gem, one minor/patch gem and one current gem. Edit the lockfile, not the recorded responses, to get that mix. If the network is unavailable, the worker writes `.ard/880/network-request.md` rather than inventing responses.

### Test plan
Command: `make lint test` (or `go test ./internal/roles/ -run Lts`). All tests are offline.
- `gemlock golden` (`gems/rails_app/Gemfile.lock`): direct gems are exactly the `DEPENDENCIES` set; platform suffix stripped; transitive gems absent; `GIT` and `PATH` gems produce skip lines.
- `gemlock private source`: a `GEM remote: https://gems.example.com/` makes the program error.
- `gemlock missing spec`: a dependency with no spec line errors.
- `rubygems major`: 6.1.7 → 7.1.3 gives `major: true`, and the finding has severity `medium`.
- `rubygems minor`: gives severity `low`. Equal or lower latest gives no record.
- `rubygems blocked`: `~> 7.0.0` with latest 7.1.3 gives `blocked: true`, and the body says the constraint blocks it.
- `rubygems bad response`: a missing `.version`, or a non-string, errors.
- `scan rails app` (hermetic): fingerprints `outdated:gem:.:<gem>` for the explicit outdated gems only; titles look like `rails 6.1.7 → 7.1.3 (Gemfile.lock)`; group is `gem:.`; the request log shows no transitive gem and no git/path gem.
- `scan nested dir`: `svc/Gemfile.lock` gives `outdated:gem:svc:<gem>`, and a `testdata/` or `vendor/` lockfile is ignored.
- `scan no lockfile`: a `Gemfile` alone → exit 0, a stderr skip line, no gem finding.
- `scan fail closed`: `CURL_FAIL`, a 404 for a gem, non-JSON output, a private source, each with exit 1 and empty stdout.
- Existing Go, eol and golden tests still pass unchanged.

### Risk
Medium-low. It changes only a built-in scanner role, not a protected path (`.ard/scanners/` is the live copy and is left alone). The main risks:
- Lockfile parsing edge cases (platform suffixes, `BUNDLED WITH`, `CHECKSUMS` sections). Parsing must only look at the indented structure of `GEM`, `GIT`, `PATH` and `DEPENDENCIES` and ignore other sections.
- The fail-closed behaviour matters because an absent finding closes its issue.
- Security: gem names reach a URL, so they are validated against a strict character set, and the response is length-capped. No project code runs.
- `DEPENDENCIES` includes dev and test group gems, since the lockfile does not record groups. They are still explicit gems of the app.
- Sibling language stages (#878, #879, #881–#884) edit the same `scan` and docs paragraph, so a merge conflict is likely; keep the section 7 block self-contained.

### Size
L-ish but within the limit; about 600 changed lines (fixtures are most of it). Estimate: M to L.
Files: `scanners/lts/scan`, `scanners/lts/gemlock.jq` (new), `scanners/lts/rubygems.jq` (new), `scanners/lts/Dockerfile` (comment), `lts_test.go`, `testdata/lts/gems/rails_app/Gemfile.lock` (new), `testdata/lts/rubygems/*.json` (new, 5), `testdata/lts/CAPTURE.md`, `testdata/lts/regen.sh`, and `../../docs/proposal.md`.
