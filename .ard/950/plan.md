# Plan for #950

## Implementation

### Steps

1. Edit `docs/site/roles/scanners.md` (docs only; no new page, so no `mkdocs.yml` change). Add `lts` to the "Starter roles" list in alphabetical position (after `error-codes`, before `missing-tests`). Reason: it is missing today.
2. In the same file add a new `## The lts scanner` section after "Starter roles", written for operators, in the existing terse bullet style. Every fact below was checked against `internal/roles/scanners/lts/scan` (header comment), `eol.jq`, `outdated.jq`, `products.json` and `docs/proposal.md` line 259:
   - **What it checks:** (a) end of life of components, via the endoflife.date v1 API (`https://endoflife.date/api/v1/products/<slug>`), one request per referenced product; (b) outdated direct dependencies per language.
   - **EOL references read:** `toolchain` line (else `go` directive) of `go.mod`; `engines.node` and a few npm packages of `package.json`; Dockerfile `FROM` lines (`Dockerfile`, `Dockerfile.*`, `*.Dockerfile`, `Containerfile`); `values.yaml` image entries beside each `Chart.yaml`. `products.json` (human-owned, in the role directory) maps Docker image names and a few npm packages to endoflife.date slugs; names not in it are skipped with a log line.
   - **EOL finding shape:** fingerprint `eol:<product>:<cycle>` (e.g. `eol:nodejs:18`), one finding per product and release cycle listing every referencing file, group = product, title carries the date (`Go 1.21: end of life 2024-08-13`).
   - **EOL severity:** `high` at or past end of life, `medium` within 90 days, `low` within 180 days, otherwise no finding. A component referenced only by floors (a `go` directive, `engines.node`, an npm range) is capped at `medium`.
   - **Outdated dependencies, languages and manifests:** Go (`go.mod`, `go list -u`), JavaScript/TypeScript/Node.js (`package.json`; npm, pnpm, yarn classic; yarn berry and bun skipped), Python (`requirements*.txt`, `pyproject.toml`, `Pipfile`), Ruby (`Gemfile.lock`; a Gemfile without a lock is skipped), Java/Kotlin (`pom.xml`, Gradle version catalog, literal coordinates in `build.gradle[.kts]`), Rust (`Cargo.toml`), PHP (`composer.json`; uses `composer.lock` when present, else Packagist), .NET (`*.csproj`/`*.fsproj`/`*.vbproj`, `Directory.Packages.props`).
   - **Outdated finding shape:** one finding per outdated direct dependency per manifest directory; fingerprint `outdated:<go|npm|gem|pypi|maven|gradle|cargo|composer|nuget>:<dir>:<name>`, group `<kind>:<dir>`; title `<module> <current> → <latest> (<dir>/go.mod)` for Go. Indirect dependencies never appear.
   - **Outdated severity:** `low` for Go always (`go list -u` reports same-major updates only); for every other language `medium` when the latest is a new major (Rust 0.x: a new minor), else `low`. Never `high`.
   - **Fail closed:** any API or registry failure (a 404 included), unparsable manifest or tool output, a private registry or alternate index fails the run with nothing on stdout, so no issue is closed or filed from partial results. A missing required tool exits 2 (`go`, `npm`/`pnpm`/`yarn`, `composer`+`php`, `yq` only when a matching manifest exists). Say how this surfaces to an operator the way other pages describe a failed scan.
   - **Registries contacted:** endoflife.date; `proxy.golang.org` and `sum.golang.org`; `registry.npmjs.org`; `rubygems.org`; `pypi.org`; `repo1.maven.org` (Maven Central only); `index.crates.io`; `repo.packagist.org`; `api.nuget.org`. No credentials sent; repo text never reaches a URL. Note the executor must allow this network (link [Configuration](../configuration.md) / the network setting only if that page documents it; verify first).
   - **Never runs project code:** no install, build, `mvn`/`gradle`/`cargo`/`dotnet`/`pip`, no lifecycle scripts or plugins; manifests are read as data; the Gemfile is never evaluated.
   - **Config:** the default override is `every: 7d, max_open: 5, group_size: 1, autoclose: true` (docs/proposal.md line 511); state only if verified against `internal/config/defaults.go` or the `ard init` starter config.
3. Where the audit differs from the code, follow the code and say so in the PR body. Differences found while planning: the issue lists no severity detail, and Go is always `low`, not "medium on major"; "outdated" for PHP without a lockfile and Python without a lock use the declared range's lower bound; the page's starter list names scanners (`error-codes`, `trufflehog`, `trufflehog-history`) that are under `internal/roles/scanners/` but not in this repo's own `.ard/scanners/`; keep them, they are starter roles.
4. Check for an existing mention in `docs/site/roles/index.md` and `docs/site/getting-started.md` of the starter scanner list; if either lists scanners, add `lts` there with a link to the new section. (Do not touch #949's role-file-name fixes in the same pages; rebase if it merges first.)
5. Run `mkdocs build --strict` if mkdocs is installed (see `docs/site/requirements.txt`); otherwise check relative links by hand.

### Network inputs

None.

### Test plan

Docs only; no Go tests change. Test command for the repo: `make lint test` (unchanged and should still pass).
- Link check: every relative link in the edited pages resolves (`mkdocs build --strict`, case: no warnings).
- Fact check: each claim above maps to a line in `scan`, `eol.jq`, `outdated.jq` or proposal line 259; reread the final text against them.
- Edge: do not mention `ard config keys` or other unmerged features (#872).
- Edge: no heading renamed that other pages anchor-link to.

### Risk

Low. Documentation only; no protected paths, interfaces, migrations or security code. The only risk is stating a behaviour the code does not have, mitigated by the fact list above.

### Size

S to M (roughly 40 to 80 added lines). Files: `docs/site/roles/scanners.md`; possibly `docs/site/roles/index.md` and `docs/site/getting-started.md` for one-line mentions.
