#!/usr/bin/env bash
# Local release check (make release-check): validates .goreleaser.yaml, builds a
# snapshot of all four targets and checks the artifacts and the generated cask.
#   - goreleaser check; goreleaser release --snapshot --clean --skip=publish
#   - ard binary for darwin/linux x arm64/amd64 and checksums.txt in dist/
#   - `ard version` of the host binary prints the injected tag (dist/metadata.json)
#   - the cask has no :no_check and only github.com/albertcbrown/ard/releases URLs
#   - the cask's Gatekeeper step is postflight_steps, macOS only
#   - brew audit --cask --strict runs only when brew exists, from a throwaway
#     local tap it untaps on exit; skipped when brew is absent, not run in CI.
# Needs goreleaser v2 and python3. Exit 0 ok, 1 a check failed, 2 tooling.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
for t in goreleaser python3; do
  command -v "$t" >/dev/null 2>&1 || { echo "ERROR: $t is required (goreleaser: https://goreleaser.com/install/)" >&2; exit 2; }
done
# The tap token is only read when publishing; a placeholder keeps templates rendering.
export TAP_GITHUB_TOKEN="${TAP_GITHUB_TOKEN:-snapshot-placeholder}"

fail() { echo "FAIL: $1" >&2; exit 1; }

goreleaser check
goreleaser release --snapshot --clean --skip=publish

[ -f dist/checksums.txt ] || fail "dist/checksums.txt missing"

python3 -I - <<'PY' || exit 1
import json, sys
arts = json.load(open("dist/artifacts.json"))
have = {(a["goos"], a["goarch"]) for a in arts if a.get("type") == "Binary"}
want = {(o, a) for o in ("darwin", "linux") for a in ("arm64", "amd64")}
missing = sorted(want - have)
if missing:
    print("FAIL: missing build targets:", missing, file=sys.stderr)
    sys.exit(1)
PY

tag="$(python3 -I -c 'import json; print(json.load(open("dist/metadata.json"))["tag"])')"
os="$(uname -s | tr '[:upper:]' '[:lower:]')"
arch="$(uname -m)"
case "$arch" in x86_64) arch=amd64 ;; aarch64) arch=arm64 ;; esac
bin="$(python3 -I - "$os" "$arch" <<'PY'
import json, sys
os_, arch = sys.argv[1:3]
for a in json.load(open("dist/artifacts.json")):
    if a.get("type") == "Binary" and a["goos"] == os_ and a["goarch"] == arch:
        print(a["path"]); break
PY
)"
[ -n "$bin" ] && [ -x "$bin" ] || fail "no host binary for $os/$arch in dist/"
got="$("$bin" version)"
[ "$got" = "ard $tag" ] || fail "ard version printed '$got', want 'ard $tag'"
echo "PASS: ard version = $got"

cask=dist/homebrew/Casks/ard.rb
[ -f "$cask" ] || fail "generated cask $cask missing"
! grep -q ':no_check' "$cask" || fail "cask uses :no_check"
bad="$(grep -oE 'https?://[^" ]+' "$cask" | grep -v '^https://github.com/albertcbrown/ard/releases/' | grep -v '^https://github.com/albertcbrown/ard$' || true)"
[ -z "$bad" ] || fail "cask has URLs outside the release: $bad"
echo "PASS: cask has sha256 only and release URLs only"
grep -q '^  postflight_steps do$' "$cask" || fail "cask has no postflight_steps (Gatekeeper quarantine clear)"
grep -A1 '^  postflight_steps do$' "$cask" | grep -q '^    on_macos do$' || fail "cask postflight_steps is not limited to macOS"
echo "PASS: cask clears quarantine in postflight_steps, macOS only"

# brew refuses to audit a cask by path, so audit it from a throwaway local tap
# (created, trusted, then untapped on exit).
if command -v brew >/dev/null 2>&1; then
  export HOMEBREW_NO_AUTO_UPDATE=1 HOMEBREW_NO_ANALYTICS=1
  tap=ard-release-check/local
  brew untap "$tap" >/dev/null 2>&1 || true
  brew tap-new --no-git "$tap" >/dev/null || { echo "ERROR: brew tap-new $tap" >&2; exit 2; }
  trap 'brew untap "$tap" >/dev/null 2>&1 || true' EXIT
  brew trust "$tap" >/dev/null 2>&1 || true # older brew has no trust; newer refuses untrusted taps
  tapdir="$(brew --repository "$tap")"
  mkdir -p "$tapdir/Casks"
  cp "$cask" "$tapdir/Casks/ard.rb"
  brew audit --cask --strict "$tap/ard" || fail "brew audit --cask --strict"
  echo "PASS: brew audit --cask --strict"
else
  echo "SKIP: brew not installed, cask not audited"
fi
