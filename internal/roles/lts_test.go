package roles

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// jqRun runs one of the lts jq programs with the given args and returns the
// output lines and any error.
func ltsJQ(t *testing.T, prog string, args ...string) ([]string, error) {
	t.Helper()
	full := append([]string{"-c", "-n"}, args...)
	full = append(full, "-f", filepath.Join("scanners", "lts", prog))
	var so, se bytes.Buffer
	cmd := exec.Command("jq", full...)
	cmd.Stdout, cmd.Stderr = &so, &se
	err := cmd.Run()
	if err != nil {
		return nil, err
	}
	s := strings.TrimSpace(so.String())
	if s == "" {
		return nil, nil
	}
	return strings.Split(s, "\n"), nil
}

func writeTemp(t *testing.T, name, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLtsRefsGolden(t *testing.T) {
	needTools(t, "jq")
	products := filepath.Join("scanners", "lts", "products.json")
	cases := []struct {
		name string
		in   string
		want []string
	}{
		{"go directive is a floor", `{"kind":"gomod","path":"go.mod","text":"module x\n\ngo 1.21\n"}`,
			[]string{`{"product":"go","version":"1.21","path":"go.mod","line":3,"ref":"go 1.21","floor":true}`}},
		{"toolchain wins", `{"kind":"gomod","path":"go.mod","text":"go 1.21\ntoolchain go1.21.5\n"}`,
			[]string{`{"product":"go","version":"1.21.5","path":"go.mod","line":2,"ref":"toolchain go1.21.5","floor":false}`}},
		{"engines lowest bound", `{"kind":"packagejson","path":"package.json","text":"{\"engines\":{\"node\":\">=16.0.0 <21\"}}"}`,
			[]string{`{"product":"nodejs","version":"16.0.0","path":"package.json","line":1,"ref":"engines.node >=16.0.0 <21","floor":true}`}},
		{"engines or-range", `{"kind":"packagejson","path":"package.json","text":"{\"engines\":{\"node\":\"^20 || ^18\"}}"}`,
			[]string{`{"product":"nodejs","version":"18","path":"package.json","line":1,"ref":"engines.node ^20 || ^18","floor":true}`}},
		{"engines star skipped", `{"kind":"packagejson","path":"package.json","text":"{\"engines\":{\"node\":\"*\"}}"}`,
			[]string{`{"skip":"engines.node range not understood in package.json"}`}},
		{"npm table only", `{"kind":"packagejson","path":"package.json","text":"{\"dependencies\":{\"vue\":\"^2.6\",\"left-pad\":\"1.0.0\"}}"}`,
			[]string{`{"product":"vue","version":"2.6","path":"package.json","line":1,"ref":"vue ^2.6","floor":true}`}},
		{"dockerfile matrix", `{"kind":"dockerfile","path":"Dockerfile","text":"ARG GO_IMAGE=golang:1.21\nFROM ${GO_IMAGE} AS build\nFROM --platform=$BUILDPLATFORM node:18-alpine\nFROM build\nFROM scratch\nFROM docker.io/library/python:3.8@sha256:abc\nfrom ubuntu:jammy\nFROM node:latest\nFROM ${UNSET}\nFROM ghcr.io/x/y:1\n"}`,
			[]string{
				`{"product":"go","version":"1.21","path":"Dockerfile","line":2,"ref":"FROM ${GO_IMAGE} AS build","floor":false}`,
				`{"product":"nodejs","version":"18","path":"Dockerfile","line":3,"ref":"FROM --platform=$BUILDPLATFORM node:18-alpine","floor":false}`,
				`{"product":"python","version":"3.8","path":"Dockerfile","line":6,"ref":"FROM docker.io/library/python:3.8@sha256:abc","floor":false}`,
				`{"product":"ubuntu","version":"jammy","path":"Dockerfile","line":7,"ref":"from ubuntu:jammy","floor":false}`,
				`{"skip":"unmapped image ghcr.io/x/y (Dockerfile)"}`,
				`{"skip":"unpinned tag for node (Dockerfile:8)"}`,
				`{"skip":"unresolved image \"${UNSET}\" (Dockerfile:9)"}`,
			}},
		{"helm", `{"kind":"helmvalues","path":"c/values.yaml","json":{"image":{"repository":"redis","tag":"7.0.5"},"sub":{"image":"nginx:1.25","db":{"image":{"repository":"postgres","tag":12}},"x":{"repository":"quay.io/a/b","tag":"1"}}}}`,
			[]string{
				`{"product":"nginx","version":"1.25","path":"c/values.yaml","line":0,"ref":"image nginx:1.25","floor":false}`,
				`{"product":"postgresql","version":"12","path":"c/values.yaml","line":0,"ref":"repository postgres tag 12","floor":false}`,
				`{"product":"redis","version":"7.0.5","path":"c/values.yaml","line":0,"ref":"repository redis tag 7.0.5","floor":false}`,
				`{"skip":"unmapped image quay.io/a/b (c/values.yaml)"}`,
			}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := writeTemp(t, "in.jsonl", c.in+"\n")
			got, err := ltsJQ(t, "refs.jq", "--slurpfile", "in", in, "--slurpfile", "map", products)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Join(got, "\n") != strings.Join(c.want, "\n") {
				t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(c.want, "\n"))
			}
		})
	}
	t.Run("unparseable package.json fails", func(t *testing.T) {
		in := writeTemp(t, "in.jsonl", `{"kind":"packagejson","path":"package.json","text":"{nope"}`+"\n")
		if _, err := ltsJQ(t, "refs.jq", "--slurpfile", "in", in, "--slurpfile", "map", products); err == nil {
			t.Fatal("want error")
		}
	})
}

// apiFile builds the one-array API input from the captured fixtures.
func ltsAPI(t *testing.T, products ...string) string {
	t.Helper()
	var parts []json.RawMessage
	for _, p := range products {
		b, err := os.ReadFile(filepath.Join("testdata", "lts", "api", p+".json"))
		if err != nil {
			t.Fatal(err)
		}
		parts = append(parts, b)
	}
	b, _ := json.Marshal(parts)
	return writeTemp(t, "api.json", string(b))
}

const ltsSynthetic = `{"result":{"name":"syn","label":"Syn","releases":[
{"name":"1","codename":null,"isLts":false,"isEol":true,"eolFrom":null,"isMaintained":false,"latest":{"name":"1.9"}},
{"name":"2","codename":null,"isLts":false,"isEol":false,"eolFrom":"2026-02-23","isMaintained":true,"latest":{"name":"2.9"}},
{"name":"3","codename":null,"isLts":false,"isEol":false,"eolFrom":"2026-05-24","isMaintained":true,"latest":{"name":"3.9"}},
{"name":"4","codename":null,"isLts":false,"isEol":false,"eolFrom":"2026-05-25","isMaintained":true,"latest":{"name":"4.9"}},
{"name":"5","codename":null,"isLts":false,"isEol":false,"eolFrom":null,"isMaintained":true,"latest":{"name":"5.9"}}]}}`

func TestLtsEolGolden(t *testing.T) {
	needTools(t, "jq")
	ref := func(product, version, path string, line int, text string, floor bool) string {
		b, _ := json.Marshal(map[string]any{"product": product, "version": version, "path": path, "line": line, "ref": text, "floor": floor})
		return string(b)
	}
	// today is 2026-02-23: cycle 2 is due today (high), 3 in exactly 90 days
	// (medium), 4 in 91 days (low), 1 has isEol with no date (high).
	syn := writeTemp(t, "syn.json", "["+ltsSynthetic+"]")
	cases := []struct {
		name   string
		api    string
		today  string
		refs   []string
		want   map[string]string // fingerprint -> severity
		skips  int
		errors bool
	}{
		{"past eol is high", ltsAPI(t, "go"), "2026-11-24", []string{ref("go", "1.20.3", "Dockerfile", 1, "FROM golang:1.20.3", false)}, map[string]string{"eol:go:1.20": "high"}, 0, false},
		{"supported is nothing", ltsAPI(t, "go"), "2026-11-24", []string{ref("go", "1.27.4", "Dockerfile", 1, "FROM golang:1.27", false)}, map[string]string{}, 0, false},
		{"floor only is capped", ltsAPI(t, "go"), "2026-11-24", []string{ref("go", "1.20", "go.mod", 3, "go 1.20", true)}, map[string]string{"eol:go:1.20": "medium"}, 0, false},
		{"floor plus runtime is not capped", ltsAPI(t, "go"), "2026-11-24", []string{ref("go", "1.20", "go.mod", 3, "go 1.20", true), ref("go", "1.20", "Dockerfile", 1, "FROM golang:1.20", false)}, map[string]string{"eol:go:1.20": "high"}, 0, false},
		{"two cycles two findings", ltsAPI(t, "go"), "2026-11-24", []string{ref("go", "1.20", "a/Dockerfile", 1, "FROM golang:1.20", false), ref("go", "1.19", "b/Dockerfile", 1, "FROM golang:1.19", false)}, map[string]string{"eol:go:1.19": "high", "eol:go:1.20": "high"}, 0, false},
		{"codename", ltsAPI(t, "ubuntu"), "2030-01-01", []string{ref("ubuntu", "jammy", "Dockerfile", 1, "FROM ubuntu:jammy", false)}, map[string]string{"eol:ubuntu:22.04": "high"}, 0, false},
		{"no cycle skips", ltsAPI(t, "go"), "2026-11-24", []string{ref("go", "9.9", "Dockerfile", 1, "FROM golang:9.9", false)}, map[string]string{}, 1, false},
		{"missing api product", ltsAPI(t, "go"), "2026-11-24", []string{ref("nodejs", "18", "Dockerfile", 1, "FROM node:18", false)}, nil, 0, true},
		{"isEol without date", syn, "2026-02-23", []string{ref("syn", "1", "Dockerfile", 1, "x", false)}, map[string]string{"eol:syn:1": "high"}, 0, false},
		{"due today", syn, "2026-02-23", []string{ref("syn", "2", "Dockerfile", 1, "x", false)}, map[string]string{"eol:syn:2": "high"}, 0, false},
		{"90 day boundary", syn, "2026-02-23", []string{ref("syn", "3", "Dockerfile", 1, "x", false)}, map[string]string{"eol:syn:3": "medium"}, 0, false},
		{"91 days is low", syn, "2026-02-23", []string{ref("syn", "4", "Dockerfile", 1, "x", false)}, map[string]string{"eol:syn:4": "low"}, 0, false},
		{"180 day boundary", syn, "2025-11-25", []string{ref("syn", "3", "Dockerfile", 1, "x", false)}, map[string]string{"eol:syn:3": "low"}, 0, false},
		{"beyond 180 days", syn, "2025-11-24", []string{ref("syn", "3", "Dockerfile", 1, "x", false)}, map[string]string{}, 0, false},
		{"no date not eol", syn, "2026-02-23", []string{ref("syn", "5", "Dockerfile", 1, "x", false)}, map[string]string{}, 0, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			refs := writeTemp(t, "refs.jsonl", strings.Join(c.refs, "\n")+"\n")
			got, err := ltsJQ(t, "eol.jq", "--arg", "today", c.today, "--slurpfile", "refs", refs, "--slurpfile", "api", c.api)
			if c.errors {
				if err == nil {
					t.Fatal("want error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			found, skips := map[string]string{}, 0
			for _, l := range got {
				var f struct{ Fingerprint, Severity, Group, Skip string }
				if err := json.Unmarshal([]byte(l), &f); err != nil {
					t.Fatal(err)
				}
				if f.Skip != "" {
					skips++
				} else {
					found[f.Fingerprint] = f.Severity
				}
			}
			if len(found) != len(c.want) || skips != c.skips {
				t.Fatalf("got %v (%d skips), want %v (%d skips)", found, skips, c.want, c.skips)
			}
			for k, v := range c.want {
				if found[k] != v {
					t.Errorf("%s: severity %q, want %q", k, found[k], v)
				}
			}
		})
	}

	t.Run("one finding lists all files, title and shape", func(t *testing.T) {
		refs := writeTemp(t, "refs.jsonl", ref("go", "1.20", "b/go.mod", 3, "go 1.20", true)+"\n"+ref("go", "1.20.1", "a/Dockerfile", 1, "FROM golang:1.20.1", false)+"\n")
		got, err := ltsJQ(t, "eol.jq", "--arg", "today", "2026-11-24", "--slurpfile", "refs", refs, "--slurpfile", "api", ltsAPI(t, "go"))
		if err != nil || len(got) != 1 {
			t.Fatalf("%v %v", got, err)
		}
		if !strings.HasPrefix(got[0], `{"fingerprint":"eol:go:1.20","title":"Go 1.20: end of life 2024-02-06","severity":"high","group":"go","files":["a/Dockerfile","b/go.mod"],"body":"`) {
			t.Errorf("unexpected: %s", got[0])
		}
		f := decode(t, []byte(got[0]))
		if !strings.Contains(f[0].Body, "- `a/Dockerfile:1`: `FROM golang:1.20.1`\n- `b/go.mod:3`: `go 1.20`") {
			t.Errorf("body: %s", f[0].Body)
		}
	})
	t.Run("hostile text is inert and refs are truncated", func(t *testing.T) {
		var refs []string
		refs = append(refs, ref("go", "1.20", "Dockerfile", 1, "FROM `x`\n@evil <!-- "+strings.Repeat("a", 300), false))
		for i := 2; i <= 52; i++ {
			refs = append(refs, ref("go", "1.20", "f"+string(rune('a'+i%26))+strings.Repeat("z", i)+"/Dockerfile", 1, "FROM golang:1.20", false))
		}
		in := writeTemp(t, "refs.jsonl", strings.Join(refs, "\n")+"\n")
		got, err := ltsJQ(t, "eol.jq", "--arg", "today", "2026-11-24", "--slurpfile", "refs", in, "--slurpfile", "api", ltsAPI(t, "go"))
		if err != nil || len(got) != 1 {
			t.Fatalf("%v %v", got, err)
		}
		body := decode(t, []byte(got[0]))[0].Body
		if !strings.Contains(body, "…and 2 more") || strings.Count(body, "\n- `") != 50 {
			t.Errorf("not truncated: %d refs", strings.Count(body, "\n- `"))
		}
		if !strings.Contains(body, "- `Dockerfile:1`: `FROM x @evil <!-- aaa") || strings.Contains(body, strings.Repeat("a", 201)) {
			t.Errorf("hostile ref not neutralised: %.300s", body)
		}
	})
}

// ltsEnv is a hermetic scan environment: a fake curl serving the captured API
// fixtures, plus jq (and optionally yq) and the system's basic tools.
type ltsEnv struct {
	bin, repo string
}

func newLtsEnv(t *testing.T, withYq bool) *ltsEnv {
	t.Helper()
	e := &ltsEnv{bin: t.TempDir(), repo: t.TempDir()}
	tools := []string{"jq"}
	if withYq {
		tools = append(tools, "yq")
	}
	if !withYq {
		// run puts /usr/bin and /bin on PATH for the shell utilities, so a
		// system-wide yq there (GitHub's Ubuntu runners ship one) cannot be
		// hidden; skip rather than report a false failure.
		for _, d := range []string{"/usr/bin", "/bin"} {
			if _, err := os.Stat(filepath.Join(d, "yq")); err == nil {
				t.Skipf("yq is installed in %s and cannot be hidden from the scan", d)
			}
		}
	}
	for _, n := range tools {
		p, err := exec.LookPath(n)
		if err != nil {
			t.Skipf("%s not available", n)
		}
		if err := os.Symlink(p, filepath.Join(e.bin, n)); err != nil {
			t.Fatal(err)
		}
	}
	api, _ := filepath.Abs(filepath.Join("testdata", "lts", "api"))
	gems, _ := filepath.Abs(filepath.Join("testdata", "lts", "rubygems"))
	pypi, _ := filepath.Abs(filepath.Join("testdata", "lts", "pypi"))
	maven, _ := filepath.Abs(filepath.Join("testdata", "lts", "maven"))
	crates, _ := filepath.Abs(filepath.Join("testdata", "lts", "crates"))
	packagist, _ := filepath.Abs(filepath.Join("testdata", "lts", "composer", "packagist"))
	nuget, _ := filepath.Abs(filepath.Join("testdata", "lts", "nuget"))
	curl := `#!/bin/sh
prev= out= url=
for a; do
  [ "$prev" = -o ] && out=$a
  prev=$a url=$a
done
[ -z "${CURL_LOG:-}" ] || echo "$url" >> "$CURL_LOG"
[ -z "${CURL_FAIL:-}" ] || exit 7
case $url in
  https://rubygems.org/api/v1/versions/*/latest.json)
    g=${url%/latest.json}; g=${g##*/}
    if [ "$g" = "${CURL_404:-}" ] || [ ! -f "` + gems + `/$g.json" ]; then printf 404; exit 0; fi
    cp "` + gems + `/$g.json" "$out"
    printf 200
    exit 0 ;;
  https://pypi.org/pypi/*/json)
    g=${url%/json}; g=${g##*/}
    if [ "$g" = "${CURL_500:-}" ]; then printf 500; exit 0; fi
    if [ "$g" = "${CURL_BADJSON:-}" ]; then echo '<html>' > "$out"; printf 200; exit 0; fi
    if [ "$g" = "${CURL_404:-}" ] || [ ! -f "` + pypi + `/$g.json" ]; then printf 404; exit 0; fi
    cp "` + pypi + `/$g.json" "$out"
    printf 200
    exit 0 ;;
  https://repo1.maven.org/maven2/*/maven-metadata.xml)
    g=${url%/maven-metadata.xml}; g=${g##*/}
    if [ "$g" = "${CURL_500:-}" ]; then printf 500; exit 0; fi
    if [ "$g" = "${CURL_BADJSON:-}" ]; then echo '<html>' > "$out"; printf 200; exit 0; fi
    if [ "$g" = "${CURL_EMPTY:-}" ]; then : > "$out"; printf 200; exit 0; fi
    if [ "$g" = "${CURL_404:-}" ] || [ ! -f "` + maven + `/$g.xml" ]; then printf 404; exit 0; fi
    cp "` + maven + `/$g.xml" "$out"
    printf 200
    exit 0 ;;
  https://api.nuget.org/v3-flatcontainer/*/index.json)
    g=${url%/index.json}; g=${g##*/}
    if [ "$g" = "${CURL_500:-}" ]; then printf 500; exit 0; fi
    if [ "$g" = "${CURL_BADJSON:-}" ]; then echo '<html>' > "$out"; printf 200; exit 0; fi
    if [ "$g" = "${CURL_EMPTY:-}" ]; then echo '{"versions":[]}' > "$out"; printf 200; exit 0; fi
    if [ "$g" = "${CURL_404:-}" ] || [ ! -f "` + nuget + `/$g.json" ]; then printf 404; exit 0; fi
    cp "` + nuget + `/$g.json" "$out"
    printf 200
    exit 0 ;;
  https://repo.packagist.org/p2/*.json)
    g=${url%.json}; g=${g#https://repo.packagist.org/p2/}
    f=$(printf '%s' "$g" | sed 's|/|__|')
    if [ "$g" = "${CURL_500:-}" ]; then printf 500; exit 0; fi
    if [ "$g" = "${CURL_404:-}" ] || [ ! -f "` + packagist + `/$f.json" ]; then printf 404; exit 0; fi
    cp "` + packagist + `/$f.json" "$out"
    printf 200
    exit 0 ;;
  https://index.crates.io/*)
    g=${url##*/}
    if [ "$g" = "${CURL_500:-}" ]; then printf 500; exit 0; fi
    if [ "$g" = "${CURL_BADJSON:-}" ]; then echo '<html>' > "$out"; printf 200; exit 0; fi
    if [ "$g" = "${CURL_404:-}" ] || [ ! -f "` + crates + `/$g" ]; then printf 404; exit 0; fi
    cp "` + crates + `/$g" "$out"
    printf 200
    exit 0 ;;
esac
p=${url##*/}
if [ "$p" = "${CURL_404:-}" ] || [ ! -f "` + api + `/$p.json" ]; then printf 404; exit 0; fi
cp "` + api + `/$p.json" "$out"
printf 200
`
	if err := os.WriteFile(filepath.Join(e.bin, "curl"), []byte(curl), 0o755); err != nil {
		t.Fatal(err)
	}
	gl, _ := filepath.Abs(filepath.Join("testdata", "lts", "golist"))
	gobin := `#!/bin/sh
if [ "$1" = version ]; then echo "go version fake"; exit 0; fi
[ -z "${GO_ENVLOG:-}" ] || { echo "$GOFLAGS|$GOMODCACHE|$GOCACHE|$GOTOOLCHAIN|$GOPRIVATE|$PWD|$*" >> "$GO_ENVLOG"; }
[ -z "${GO_FAIL:-}" ] || { echo "go: boom" >&2; exit 1; }
[ -z "${GO_BAD:-}" ] || { echo "not json"; exit 0; }
[ "${GO_FAIL_DIR:-}" != "$(basename "$PWD")" ] || { echo "go: boom" >&2; exit 1; }
case $(basename "$PWD") in
  api) cat "` + gl + `/api.json" ;;
  empty) cat "` + gl + `/empty.json" ;;
  *) cat "` + gl + `/root.json" ;;
esac
`
	if err := os.WriteFile(filepath.Join(e.bin, "go"), []byte(gobin), 0o755); err != nil {
		t.Fatal(err)
	}
	co, _ := filepath.Abs(filepath.Join("testdata", "lts", "composer", "laravel.outdated.json"))
	composer := `#!/bin/sh
[ "$1" != --version ] || { echo "Composer version fake"; exit 0; }
[ -z "${COMPOSER_ENVLOG:-}" ] || echo "$COMPOSER_HOME|$COMPOSER_CACHE_DIR|${COMPOSER_AUTH:-}|${COMPOSER_MIRROR_PATH_REPOS:-}|$PWD|$*" >> "$COMPOSER_ENVLOG"
[ -z "${COMPOSER_FAIL:-}" ] || { echo "composer: boom" >&2; exit 1; }
[ -z "${COMPOSER_BAD:-}" ] || { echo "not json"; exit 0; }
cat "` + co + `"
`
	if err := os.WriteFile(filepath.Join(e.bin, "composer"), []byte(composer), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(e.bin, "php"), []byte("#!/bin/sh\necho PHP fake\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	nj, _ := filepath.Abs(filepath.Join("testdata", "lts", "npm"))
	// The fake package managers log their environment and arguments, and serve
	// the fixtures: pnpm and yarn print their outdated output (exit 1, as the
	// real tools do when something is outdated), npm answers `npm view`.
	jsHead := `#!/bin/sh
tool=$(basename "$0")
[ -z "${JS_ENVLOG:-}" ] || echo "$tool|$PWD|$npm_config_cache|$npm_config_ignore_scripts|$HOME|${NPM_TOKEN:-}|$npm_config_registry|$*" >> "$JS_ENVLOG"
case " $* " in *" install "*|*" add "*|*" ci "*) echo "$tool: install called" >&2; exit 9 ;; esac
`
	jsOut := jsHead + `[ -z "${JS_FAIL:-}" ] || { echo "$tool: boom" >&2; exit 2; }
[ -z "${JS_BAD:-}" ] || { echo "not json"; exit 1; }
[ -z "${JS_BAD0:-}" ] || { echo "not json"; exit 0; }
[ -z "${JS_EMPTY:-}" ] || exit 0
[ -z "${JS_SHAPE:-}" ] || { echo '[1,2]'; exit 1; }
cat "` + nj + `/EXT"
exit "${JS_EXIT:-1}"
`
	for tool, ext := range map[string]string{"pnpm": "pnpm-outdated.json", "yarn": "yarn-outdated.ndjson"} {
		if err := os.WriteFile(filepath.Join(e.bin, tool), []byte(strings.Replace(jsOut, "EXT", ext, 1)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	npmbin := jsHead + `[ -z "${NPM_FAIL:-}" ] || { echo "npm error code E401" >&2; echo '{"error":{"code":"E401"}}'; exit 1; }
[ "$1" = view ] || exit 9
spec=$2
case $spec in
  @*) rest=${spec#@}; case $rest in *@*) name=@${rest%%@*} ;; *) name=$spec ;; esac ;;
  *@*) name=${spec%%@*} ;;
  *) name=$spec ;;
esac
if [ "$3" = dist-tags.latest ]; then field=latest; else field=wanted; fi
out=$(jq -c --arg n "$name" --arg f "$field" '.[$n][$f] // empty' "` + nj + `/registry.json")
[ -n "$out" ] || { echo '{"error":{"code":"E404"}}'; exit 1; }
echo "$out"
`
	if err := os.WriteFile(filepath.Join(e.bin, "npm"), []byte(npmbin), 0o755); err != nil {
		t.Fatal(err)
	}
	return e
}

func (e *ltsEnv) run(t *testing.T, files map[string]string, extra ...string) (string, string, int) {
	t.Helper()
	for p, c := range files {
		full := filepath.Join(e.repo, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	scan, _ := filepath.Abs(filepath.Join("scanners", "lts", "scan"))
	cmd := exec.Command(scan)
	cmd.Dir = e.repo
	cmd.Env = append([]string{"PATH=" + e.bin + ":/usr/bin:/bin", "HOME=/nonexistent", "TMPDIR=" + t.TempDir(), "LTS_TODAY=2026-11-24"}, extra...)
	var so, se bytes.Buffer
	cmd.Stdout, cmd.Stderr = &so, &se
	code := 0
	if err := cmd.Run(); err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatal(err)
		}
		code = ee.ExitCode()
	}
	return so.String(), se.String(), code
}

func TestLtsScanHermetic(t *testing.T) {
	needTools(t, "jq")
	t.Run("empty repo", func(t *testing.T) {
		out, _, code := newLtsEnv(t, false).run(t, nil)
		if code != 0 || out != "" {
			t.Errorf("code %d out %q", code, out)
		}
	})
	t.Run("mixed repo", func(t *testing.T) {
		out, _, code := newLtsEnv(t, false).run(t, map[string]string{
			"go.mod":                        "module x\n\ngo 1.20\n",
			"svc/Dockerfile":                "FROM node:16-alpine\nFROM debian:bookworm\n",
			"testdata/old/Dockerfile":       "FROM python:2.7\n",
			"web/node_modules/x/Dockerfile": "FROM python:2.7\n",
		})
		if code != 0 {
			t.Fatalf("code %d", code)
		}
		got := map[string]string{}
		for _, f := range decode(t, []byte(out)) {
			got[f.Fingerprint] = f.Severity
		}
		want := map[string]string{"eol:go:1.20": "medium", "eol:nodejs:16": "high", "outdated:go:.:github.com/x/y": "low"}
		if len(got) != 3 || got["outdated:go:.:github.com/x/y"] != "low" || got["eol:go:1.20"] != want["eol:go:1.20"] || got["eol:nodejs:16"] != want["eol:nodejs:16"] {
			t.Errorf("got %v, want %v", got, want)
		}
	})
	t.Run("excluded dirs", func(t *testing.T) {
		old := "FROM python:2.7\n"
		out, se, code := newLtsEnv(t, false).run(t, map[string]string{
			".ard/x/Dockerfile":              old,
			".worktrees/w/Dockerfile":        old,
			".claude/worktrees/w/Dockerfile": old,
			"sub/Dockerfile":                 old,
			"sub/.git":                       "gitdir: /elsewhere\n",
		})
		if code != 0 || out != "" {
			t.Errorf("code %d out %q", code, out)
		}
		for _, l := range []string{"lts: skipping .ard (.ard)", "lts: skipping .worktrees (worktrees)",
			"lts: skipping .claude/worktrees (worktrees)", "lts: skipping sub (nested checkout)"} {
			if !strings.Contains(se, l+"\n") {
				t.Errorf("stderr lacks %q:\n%s", l, se)
			}
		}
	})
	t.Run("helm values", func(t *testing.T) {
		out, _, code := newLtsEnv(t, true).run(t, map[string]string{
			"chart/Chart.yaml":  "name: c\nversion: 1.0.0\n",
			"chart/values.yaml": "image:\n  repository: redis\n  tag: \"5.0.14\"\n",
		})
		fs := decode(t, []byte(out))
		if code != 0 || len(fs) != 1 || fs[0].Fingerprint != "eol:redis:5.0" {
			t.Errorf("code %d out %q", code, out)
		}
	})
	t.Run("outdated go modules", func(t *testing.T) {
		e := newLtsEnv(t, false)
		envlog := filepath.Join(t.TempDir(), "env.log")
		out, _, code := e.run(t, map[string]string{
			"go.mod":            "module example.com/app\n\ngo 1.25\n",
			"svc/api/go.mod":    "module example.com/api\n\ngo 1.25\n",
			"testdata/x/go.mod": "module x\n",
			"vendor/v/go.mod":   "module v\n",
		}, "GO_ENVLOG="+envlog, "GOPRIVATE=evil", "GOFLAGS=-toolexec=evil")
		if code != 0 {
			t.Fatalf("code %d", code)
		}
		var titles []string
		for _, f := range decode(t, []byte(out)) {
			if strings.HasPrefix(f.Fingerprint, "outdated:") {
				titles = append(titles, f.Fingerprint+"|"+f.Title+"|"+f.Severity)
			}
		}
		want := []string{
			"outdated:go:.:github.com/x/y|github.com/x/y v1.2.0 → v1.3.1 (go.mod)|low",
			"outdated:go:svc/api:example.com/lib/v2|example.com/lib/v2 v2.4.0 → v2.4.3 (svc/api/go.mod)|low",
			"outdated:go:svc/api:github.com/a/b|github.com/a/b v1.0.0 → v1.0.1 (svc/api/go.mod)|low",
		}
		if strings.Join(titles, "\n") != strings.Join(want, "\n") {
			t.Errorf("got:\n%s\nwant:\n%s", strings.Join(titles, "\n"), strings.Join(want, "\n"))
		}
		log, _ := os.ReadFile(envlog)
		lines := strings.Split(strings.TrimSpace(string(log)), "\n")
		if len(lines) != 2 {
			t.Fatalf("go ran %d times: %q", len(lines), log)
		}
		for _, l := range lines {
			f := strings.Split(l, "|")
			tmp := filepath.Dir(filepath.Dir(f[1]))
			if f[0] != "-mod=mod" || !strings.Contains(f[1], "ard-lts.") || !strings.HasSuffix(f[1], "/gomod") ||
				!strings.HasSuffix(f[2], "/gocache") || !strings.HasPrefix(f[2], filepath.Dir(f[1])) || f[3] != "local" || f[4] != "" || tmp == "" {
				t.Errorf("bad go env: %q", l)
			}
		}
	})
	t.Run("go list with no modules", func(t *testing.T) {
		out, _, code := newLtsEnv(t, false).run(t, map[string]string{"empty/go.mod": "module e\n"})
		if code != 0 || strings.Contains(out, "outdated:") {
			t.Errorf("code %d out %q", code, out)
		}
	})
	t.Run("go not needed without go.mod", func(t *testing.T) {
		e := newLtsEnv(t, false)
		if err := os.Remove(filepath.Join(e.bin, "go")); err != nil {
			t.Fatal(err)
		}
		out, _, code := e.run(t, nil)
		if code != 0 || out != "" {
			t.Errorf("code %d out %q", code, out)
		}
	})
	t.Run("go missing with go.mod", func(t *testing.T) {
		e := newLtsEnv(t, false)
		if err := os.Remove(filepath.Join(e.bin, "go")); err != nil {
			t.Fatal(err)
		}
		out, _, code := e.run(t, map[string]string{"go.mod": "module x\n"})
		if code != 2 || out != "" {
			t.Errorf("code %d out %q", code, out)
		}
	})
	railsLock, err := os.ReadFile(filepath.Join("testdata", "lts", "gems", "rails_app", "Gemfile.lock"))
	if err != nil {
		t.Fatal(err)
	}
	t.Run("rails app", func(t *testing.T) {
		e := newLtsEnv(t, false)
		curlLog := filepath.Join(t.TempDir(), "curl.log")
		out, errOut, code := e.run(t, map[string]string{
			"Gemfile.lock":            string(railsLock),
			"svc/Gemfile.lock":        string(railsLock),
			"testdata/x/Gemfile.lock": string(railsLock),
			"vendor/v/Gemfile.lock":   string(railsLock),
			"nolock/Gemfile":          "source 'https://rubygems.org'\n",
			"locked/Gemfile":          "source 'https://rubygems.org'\n",
		}, "CURL_LOG="+curlLog)
		if code != 0 {
			t.Fatalf("code %d: %s", code, errOut)
		}
		var got []string
		for _, f := range decode(t, []byte(out)) {
			if strings.HasPrefix(f.Fingerprint, "outdated:gem:") {
				got = append(got, f.Fingerprint+"|"+f.Group+"|"+f.Title+"|"+f.Severity)
			}
		}
		var want []string
		for _, d := range []string{".", "svc"} {
			path := "Gemfile.lock"
			if d != "." {
				path = d + "/Gemfile.lock"
			}
			for _, g := range [][3]string{
				{"bootsnap", "1.18.3 → 1.27.0", "low"}, {"pg", "1.5.4 → 1.7.1", "low"},
				{"rails", "7.1.3 → 8.1.4.1", "medium"}, {"rspec-rails", "6.1.0 → 8.1.0", "medium"},
			} {
				want = append(want, "outdated:gem:"+d+":"+g[0]+"|gem:"+d+"|"+g[0]+" "+g[1]+" ("+path+")|"+g[2])
			}
		}
		// sorted by fingerprint: "." sorts before "svc"
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
		log, _ := os.ReadFile(curlLog)
		urls := strings.Fields(string(log))
		if len(urls) != 5 {
			t.Errorf("want 5 requests (one per distinct direct gem), got %v", urls)
		}
		for _, u := range urls {
			for _, bad := range []string{"actionpack", "nokogiri", "internal_lib", "local_gem"} {
				if strings.Contains(u, "/"+bad+"/") {
					t.Errorf("queried %s", u)
				}
			}
		}
		if !strings.Contains(errOut, "internal_lib comes from a git/path source") ||
			!strings.Contains(errOut, "nolock/Gemfile: no Gemfile.lock, skipped") ||
			!strings.Contains(errOut, "locked/Gemfile: no Gemfile.lock, skipped") {
			t.Errorf("stderr: %s", errOut)
		}
	})
	t.Run("gemfile without lockfile", func(t *testing.T) {
		out, errOut, code := newLtsEnv(t, false).run(t, map[string]string{"Gemfile": "source 'x'\n"})
		if code != 0 || out != "" || !strings.Contains(errOut, "Gemfile: no Gemfile.lock, skipped") {
			t.Errorf("code %d out %q err %q", code, out, errOut)
		}
	})
	failures := []struct {
		name  string
		files map[string]string
		extra []string
		yq    bool
		code  int
	}{
		{"mapped product 404", map[string]string{"Dockerfile": "FROM node:16\n"}, []string{"CURL_404=nodejs"}, false, 1},
		{"curl error", map[string]string{"Dockerfile": "FROM node:16\n"}, []string{"CURL_FAIL=1"}, false, 1},
		{"bad package.json", map[string]string{"package.json": "{nope", "Dockerfile": "FROM node:16\n"}, nil, false, 1},
		{"go list fails", map[string]string{"go.mod": "module x\n"}, []string{"GO_FAIL=1"}, false, 1},
		{"go list unparsable", map[string]string{"go.mod": "module x\n"}, []string{"GO_BAD=1"}, false, 1},
		{"second go.mod fails", map[string]string{"go.mod": "module x\n", "svc/api/go.mod": "module y\n"}, []string{"GO_FAIL_DIR=api"}, false, 1},
		{"gem registry error", map[string]string{"Gemfile.lock": string(railsLock)}, []string{"CURL_FAIL=1"}, false, 1},
		{"gem 404", map[string]string{"Gemfile.lock": string(railsLock)}, []string{"CURL_404=pg"}, false, 1},
		{"gem without recorded answer", map[string]string{"Gemfile.lock": strings.Replace(string(railsLock), "  bootsnap\n", "  bootsnap\n  nokogiri\n", 1)}, nil, false, 1},
		{"private gem source", map[string]string{"Gemfile.lock": strings.Replace(string(railsLock), "https://rubygems.org/", "https://gems.example.com/", 1)}, nil, false, 1},
		{"bad LTS_TODAY", nil, []string{"LTS_TODAY=tomorrow"}, false, 1},
		{"Chart.yaml without yq", map[string]string{"c/Chart.yaml": "name: c\n"}, nil, false, 2},
		{"pyproject.toml without yq", map[string]string{"pyproject.toml": "[project]\nname = \"x\"\n"}, nil, false, 2},
		{"Pipfile without yq", map[string]string{"Pipfile": "[packages]\n"}, nil, false, 2},
	}
	for _, c := range failures {
		t.Run(c.name, func(t *testing.T) {
			out, _, code := newLtsEnv(t, c.yq).run(t, c.files, c.extra...)
			if code != c.code || out != "" {
				t.Errorf("code %d (want %d), stdout %q", code, c.code, out)
			}
		})
	}
}

func TestLtsOutdatedGolden(t *testing.T) {
	needTools(t, "jq")
	gl := func(name string) string {
		b, err := os.ReadFile(filepath.Join("testdata", "lts", "golist", name))
		if err != nil {
			t.Fatal(err)
		}
		return writeTemp(t, name, string(b))
	}
	parse := func(file, dir string) ([]string, error) {
		path := "go.mod"
		if dir != "." {
			path = dir + "/go.mod"
		}
		return ltsJQ(t, "gomod.jq", "--arg", "dir", dir, "--arg", "path", path, "--slurpfile", "gl", file)
	}
	findings := func(t *testing.T, recs []string) []string {
		t.Helper()
		in := writeTemp(t, "deps.jsonl", strings.Join(recs, "\n")+"\n")
		got, err := ltsJQ(t, "outdated.jq", "--slurpfile", "deps", in)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	t.Run("direct update only", func(t *testing.T) {
		recs, err := parse(gl("root.json"), ".")
		if err != nil || len(recs) != 1 {
			t.Fatalf("%v %v", recs, err)
		}
		got := findings(t, recs)
		want := `{"fingerprint":"outdated:go:.:github.com/x/y","group":"go:.","title":"github.com/x/y v1.2.0 → v1.3.1 (go.mod)","severity":"low","files":["go.mod"],`
		if len(got) != 1 || !strings.HasPrefix(got[0], want) {
			t.Errorf("got %v", got)
		}
	})
	t.Run("nested dir and sorted", func(t *testing.T) {
		recs, err := parse(gl("api.json"), "svc/api")
		if err != nil {
			t.Fatal(err)
		}
		got := findings(t, recs)
		if len(got) != 2 || !strings.Contains(got[0], `"fingerprint":"outdated:go:svc/api:example.com/lib/v2"`) || !strings.Contains(got[0], `(svc/api/go.mod)"`) {
			t.Errorf("got %v", got)
		}
	})
	t.Run("empty stream", func(t *testing.T) {
		recs, err := parse(gl("empty.json"), ".")
		if err != nil || len(recs) != 0 {
			t.Errorf("%v %v", recs, err)
		}
	})
	t.Run("severity and fingerprint", func(t *testing.T) {
		a := `{"ecosystem":"x","dir":".","path":"m","package":"p","current":"1","latest":"2","major":true,"blocked":true}`
		b := `{"ecosystem":"x","dir":".","path":"m","package":"p","current":"1","latest":"3","major":false}`
		ga, gb := findings(t, []string{a}), findings(t, []string{b})
		if !strings.Contains(ga[0], `"severity":"medium"`) || !strings.Contains(gb[0], `"severity":"low"`) {
			t.Errorf("%v %v", ga, gb)
		}
		if !strings.Contains(ga[0], "constraint blocks") {
			t.Errorf("no blocked note: %v", ga)
		}
		if strings.Contains(ga[0]+gb[0], `"high"`) || !strings.Contains(ga[0], `"fingerprint":"outdated:x:.:p"`) || !strings.Contains(gb[0], `"fingerprint":"outdated:x:.:p"`) {
			t.Errorf("%v %v", ga, gb)
		}
	})
	t.Run("hostile strings cleaned", func(t *testing.T) {
		a := `{"ecosystem":"go","dir":".","path":"go.mod","package":"a` + "`" + `b\nc","current":"v1","latest":"v2","major":false}`
		got := findings(t, []string{a})
		if len(got) != 1 || strings.Contains(got[0], "`b") || strings.Contains(got[0], `\n"`) && strings.Contains(got[0], "a`") {
			t.Errorf("%v", got)
		}
		if !strings.Contains(got[0], `"title":"ab c v1`) {
			t.Errorf("not cleaned: %v", got)
		}
	})
	t.Run("record without Path or Version errors", func(t *testing.T) {
		for _, in := range []string{`{"Version":"v1","Update":{"Version":"v2"}}`, `{"Path":"a","Update":{"Version":"v2"}}`} {
			if _, err := parse(writeTemp(t, "bad.json", in), "."); err == nil {
				t.Errorf("want error for %s", in)
			}
		}
	})
}

func TestLtsNpmGolden(t *testing.T) {
	needTools(t, "jq")
	fx := func(name string) string {
		b, err := os.ReadFile(filepath.Join("testdata", "lts", "npm", name))
		if err != nil {
			t.Fatal(err)
		}
		return writeTemp(t, name, string(b))
	}
	pj := `{"dependencies":{"left-pad":"1.0.0"},"devDependencies":{"semver":"^6.0.0"},"peerDependencies":{"react":"^17"},"optionalDependencies":{"fsevents":"^1"}}`
	parse := func(o, m, dir string) ([]string, error) {
		return ltsJQ(t, "npm.jq", "--arg", "dir", dir, "--arg", "path", dir+"/package.json", "--slurpfile", "o", o, "--slurpfile", "m", writeTemp(t, "package.json", m))
	}
	for _, name := range []string{"pnpm-outdated.json", "yarn-outdated.ndjson"} {
		t.Run(name, func(t *testing.T) {
			got, err := parse(fx(name), pj, "web")
			if err != nil || len(got) != 2 {
				t.Fatalf("%v %v", got, err)
			}
			// undeclared "ms" is ignored; semver is a new major, left-pad is not.
			want := map[string]string{
				"left-pad": `{"ecosystem":"npm","dir":"web","path":"web/package.json","package":"left-pad","current":"1.0.0","latest":"1.3.0","major":false,"blocked":true}`,
				"semver":   `{"ecosystem":"npm","dir":"web","path":"web/package.json","package":"semver","current":"6.3.2","latest":"7.8.6","major":true,"blocked":true}`,
			}
			for _, g := range got {
				var r struct{ Package string }
				if err := json.Unmarshal([]byte(g), &r); err != nil || want[r.Package] != g {
					t.Errorf("got %s", g)
				}
			}
		})
	}
	t.Run("dev peer and optional are included", func(t *testing.T) {
		o := writeTemp(t, "o.json", `{"a":{"current":"1.0.0","latest":"1.1.0","wanted":"1.1.0"},"b":{"current":"1.0.0","latest":"1.0.1","wanted":"1.0.1"},"c":{"current":"2.0.0","latest":"3.0.0","wanted":"2.0.0"},"d":{"current":"1.0.0","latest":"1.0.0","wanted":"1.0.0"},"e":{"latest":"1.0.0"}}`)
		got, err := parse(o, `{"devDependencies":{"a":"^1"},"peerDependencies":{"b":"^1"},"optionalDependencies":{"c":"^2","d":"1","e":"1"}}`, ".")
		if err != nil || len(got) != 3 {
			t.Errorf("%v %v", got, err)
		}
	})
	t.Run("empty means nothing outdated", func(t *testing.T) {
		got, err := parse(writeTemp(t, "o.json", ""), pj, ".")
		if err != nil || len(got) != 0 {
			t.Errorf("%v %v", got, err)
		}
	})
	t.Run("unexpected shape errors", func(t *testing.T) {
		for _, in := range []string{`[1,2]`, `{"a":1}`, `"x"`, `{"a":{}} {"b":{}}`} {
			if _, err := parse(writeTemp(t, "o.json", in), pj, "."); err == nil {
				t.Errorf("want error for %s", in)
			}
		}
	})
	t.Run("lock lookup", func(t *testing.T) {
		lock := fx("package-lock.json")
		look := func(rel, m string, lockless bool, l string) []string {
			args := []string{"--arg", "rel", rel, "--argjson", "lockless", "false", "--slurpfile", "m", writeTemp(t, "package.json", m), "--slurpfile", "l", l}
			if lockless {
				args[5] = "true"
			}
			got, err := ltsJQ(t, "npmlock.jq", args...)
			if err != nil {
				t.Fatal(err)
			}
			return got
		}
		got := look("packages/a", `{"dependencies":{"semver":"^5","left-pad":"1.0.0","missing":"1","alias":"npm:x@1","g":"github:a/b","f":"file:../x","@scope/lib":"^1","Bad Name":"1"}}`, false, lock)
		want := []string{`{"name":"@scope/lib","current":"1.4.0","range":"^1"}`, `{"name":"left-pad","current":"1.0.0","range":"1.0.0"}`, `{"name":"semver","current":"5.7.2","range":"^5"}`}
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("got %v", got)
		}
		got = look("", `{"dependencies":{"a":"^1.2.3","b":"~2.0.0","c":"3.0.0","d":"^1","e":"*","f":">=1.0.0","g":"1.2.3-beta"}}`, true, "/dev/null")
		if len(got) != 3 || !strings.Contains(got[0], `"current":"1.2.3"`) {
			t.Errorf("got %v", got)
		}
	})
}

func TestLtsGemlockGolden(t *testing.T) {
	needTools(t, "jq")
	lock := func(path string) string {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return writeTemp(t, "Gemfile.lock", string(b))
	}
	run := func(f string) ([]string, error) {
		return ltsJQ(t, "gemlock.jq", "--arg", "dir", ".", "--arg", "path", "Gemfile.lock", "--rawfile", "text", f)
	}
	t.Run("golden", func(t *testing.T) {
		got, err := run(lock(filepath.Join("testdata", "lts", "gems", "rails_app", "Gemfile.lock")))
		if err != nil {
			t.Fatal(err)
		}
		pre := `{"ecosystem":"gem","dir":".","path":"Gemfile.lock",`
		want := []string{
			pre + `"package":"bootsnap","current":"1.18.3","constraint":""}`,
			`{"skip":"Gemfile.lock: internal_lib comes from a git/path source"}`,
			`{"skip":"Gemfile.lock: local_gem comes from a git/path source"}`,
			pre + `"package":"pg","current":"1.5.4","constraint":"~> 1.5"}`,
			pre + `"package":"puma","current":"8.2.0","constraint":">= 5.0"}`,
			pre + `"package":"rails","current":"7.1.3","constraint":"~> 7.1.0"}`,
			pre + `"package":"rspec-rails","current":"6.1.0","constraint":"~> 6.0"}`,
		}
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	})
	t.Run("platform suffix stripped", func(t *testing.T) {
		got, err := run(writeTemp(t, "l", "GEM\n  remote: https://rubygems.org/\n  specs:\n    nokogiri (1.16.0-x86_64-linux)\n      racc (~> 1.4)\n\nDEPENDENCIES\n  nokogiri\n"))
		if err != nil || len(got) != 1 || !strings.Contains(got[0], `"current":"1.16.0"`) {
			t.Errorf("%v %v", got, err)
		}
	})
	t.Run("private source errors", func(t *testing.T) {
		if _, err := run(writeTemp(t, "l", "GEM\n  remote: https://gems.example.com/\n  specs:\n    a (1.0)\n\nDEPENDENCIES\n  a\n")); err == nil {
			t.Error("want error")
		}
	})
	t.Run("missing spec errors", func(t *testing.T) {
		if _, err := run(writeTemp(t, "l", "GEM\n  remote: https://rubygems.org/\n  specs:\n    a (1.0)\n\nDEPENDENCIES\n  a\n  b\n")); err == nil {
			t.Error("want error")
		}
	})
}

func TestLtsScanJS(t *testing.T) {
	needTools(t, "jq")
	pj := `{"name":"x","dependencies":{"left-pad":"1.0.0"},"devDependencies":{"semver":"^6.0.0"}}`
	fps := func(t *testing.T, out string) map[string]string {
		t.Helper()
		m := map[string]string{}
		for _, f := range decode(t, []byte(out)) {
			m[f.Fingerprint] = f.Severity
		}
		return m
	}
	for _, c := range []struct{ name, lock string }{{"pnpm", "pnpm-lock.yaml"}, {"yarn", "yarn.lock"}} {
		t.Run(c.name+" project", func(t *testing.T) {
			env := filepath.Join(t.TempDir(), "env.log")
			out, errs, code := newLtsEnv(t, false).run(t, map[string]string{"package.json": pj, c.lock: "x\n"}, "JS_ENVLOG="+env)
			if code != 0 {
				t.Fatalf("code %d: %s", code, errs)
			}
			got := fps(t, out)
			if len(got) != 2 || got["outdated:npm:.:left-pad"] != "low" || got["outdated:npm:.:semver"] != "medium" {
				t.Errorf("got %v", got)
			}
			if !strings.Contains(out, `"title":"semver 6.3.2 → 7.8.6 (package.json)"`) || !strings.Contains(out, `"group":"npm:."`) || !strings.Contains(out, "constraint blocks") {
				t.Errorf("out %s", out)
			}
			log, _ := os.ReadFile(env)
			if !strings.Contains(string(log), "|true|") || strings.Contains(string(log), "install") || !strings.Contains(string(log), "https://registry.npmjs.org/") {
				t.Errorf("env log %s", log)
			}
		})
	}
	t.Run("nothing outdated", func(t *testing.T) {
		out, _, code := newLtsEnv(t, false).run(t, map[string]string{"package.json": pj, "pnpm-lock.yaml": "x\n"}, "JS_EMPTY=1")
		if code != 0 || out != "" {
			t.Errorf("code %d out %q", code, out)
		}
	})
	t.Run("npm project reads the lockfile", func(t *testing.T) {
		env := filepath.Join(t.TempDir(), "env.log")
		lock, _ := os.ReadFile(filepath.Join("testdata", "lts", "npm", "package-lock.json"))
		out, errs, code := newLtsEnv(t, false).run(t, map[string]string{
			"package.json":      `{"dependencies":{"left-pad":"1.0.0","semver":"^6.0.0","ms":"^2","@scope/lib":"^1.0.0","transitive-not-declared":"1"},"devDependencies":{"tiny":"1.2.0"}}`,
			"package-lock.json": string(lock),
		}, "JS_ENVLOG="+env, "NPM_TOKEN=secret-value")
		if code != 0 {
			t.Fatalf("code %d: %s", code, errs)
		}
		got := fps(t, out)
		// ms and tiny are current; @scope/lib has a new major blocked by its range.
		if len(got) != 3 || got["outdated:npm:.:left-pad"] != "low" || got["outdated:npm:.:semver"] != "medium" || got["outdated:npm:.:@scope/lib"] != "medium" {
			t.Errorf("got %v\n%s", got, errs)
		}
		if !strings.Contains(out, "constraint blocks") {
			t.Errorf("no blocked note: %s", out)
		}
		log, _ := os.ReadFile(env)
		l := string(log)
		if strings.Contains(l, "secret-value") || strings.Contains(l, "|/nonexistent|") {
			t.Errorf("token leaked or HOME not redirected: %s", l)
		}
		for _, line := range strings.Split(strings.TrimSpace(l), "\n") {
			f := strings.Split(line, "|")
			if len(f) < 8 || !strings.Contains(f[2], "ard-lts.") || !strings.Contains(f[1], "ard-lts.") || f[3] != "true" || !strings.HasPrefix(f[7], "view ") {
				t.Errorf("unsafe call: %s", line)
			}
		}
	})
	t.Run("no lockfile uses the registry", func(t *testing.T) {
		out, errs, code := newLtsEnv(t, false).run(t, map[string]string{
			"package.json": `{"dependencies":{"left-pad":"^1.0.0","semver":"*","tiny":"latest","x":"file:../x","y":"git+https://example.com/y.git","z":"workspace:*","ms":"2.1.3"}}`,
		})
		if code != 0 {
			t.Fatalf("code %d: %s", code, errs)
		}
		got := fps(t, out)
		if len(got) != 1 || got["outdated:npm:.:left-pad"] != "low" {
			t.Errorf("got %v", got)
		}
	})
	t.Run("workspace members", func(t *testing.T) {
		env := filepath.Join(t.TempDir(), "env.log")
		out, errs, code := newLtsEnv(t, false).run(t, map[string]string{
			"package.json":                           `{"name":"root","workspaces":["packages/*"],"devDependencies":{"semver":"^6.0.0"}}`,
			"pnpm-lock.yaml":                         "x\n",
			"packages/a/package.json":                `{"name":"a","dependencies":{"left-pad":"1.0.0"}}`,
			"packages/b/package.json":                `{"name":"b","dependencies":{"unrelated":"1.0.0"}}`,
			"packages/b/node_modules/x/package.json": `{"dependencies":{"left-pad":"1.0.0"}}`,
			"testdata/f/package.json":                `{"dependencies":{"left-pad":"1.0.0"}}`,
		}, "JS_ENVLOG="+env)
		if code != 0 {
			t.Fatalf("code %d: %s", code, errs)
		}
		got := fps(t, out)
		if len(got) != 2 || got["outdated:npm:.:semver"] != "medium" || got["outdated:npm:packages/a:left-pad"] != "low" {
			t.Errorf("got %v", got)
		}
		if !strings.Contains(out, `(packages/a/package.json)"`) || !strings.Contains(out, `"group":"npm:packages/a"`) {
			t.Errorf("out %s", out)
		}
		log, _ := os.ReadFile(env)
		if n := strings.Count(string(log), "\n"); n != 3 {
			t.Errorf("want one pnpm run per manifest, got %d:\n%s", n, log)
		}
	})
	t.Run("bun and yarn berry are skipped", func(t *testing.T) {
		out, errs, code := newLtsEnv(t, false).run(t, map[string]string{
			"a/package.json": pj, "a/bun.lock": "{}",
			"b/package.json": pj, "b/yarn.lock": "x\n", "b/.yarnrc.yml": "nodeLinker: node-modules\n",
		})
		if code != 0 || out != "" || !strings.Contains(errs, "lts: skip a/package.json: bun") || !strings.Contains(errs, "lts: skip b/package.json: yarn berry") {
			t.Errorf("code %d out %q err %s", code, out, errs)
		}
	})
	fail := []struct {
		name  string
		files map[string]string
		extra []string
		code  int
	}{
		{"pnpm exit 2", map[string]string{"package.json": pj, "pnpm-lock.yaml": "x"}, []string{"JS_FAIL=1"}, 1},
		{"yarn exit 2", map[string]string{"package.json": pj, "yarn.lock": "x"}, []string{"JS_FAIL=1"}, 1},
		{"exit 1 with non-JSON", map[string]string{"package.json": pj, "pnpm-lock.yaml": "x"}, []string{"JS_BAD=1"}, 1},
		{"exit 0 with non-JSON", map[string]string{"package.json": pj, "yarn.lock": "x"}, []string{"JS_BAD0=1"}, 1},
		{"unexpected shape", map[string]string{"package.json": pj, "pnpm-lock.yaml": "x"}, []string{"JS_SHAPE=1"}, 1},
		{"registry 401", map[string]string{"package.json": pj}, []string{"NPM_FAIL=1"}, 1},
		{"unparsable package.json", map[string]string{"package.json": "{"}, nil, 1},
	}
	for _, c := range fail {
		t.Run(c.name, func(t *testing.T) {
			out, errs, code := newLtsEnv(t, false).run(t, c.files, c.extra...)
			if code != c.code || out != "" {
				t.Errorf("code %d (want %d), stdout %q, stderr %s", code, c.code, out, errs)
			}
		})
	}
	t.Run("unknown package 404 is skipped", func(t *testing.T) {
		out, errs, code := newLtsEnv(t, false).run(t, map[string]string{"package.json": `{"dependencies":{"nonexistent-pkg":"1.0.0"}}`})
		if code != 0 || out != "" || !strings.Contains(errs, "lts: skip npm view nonexistent-pkg: not found") {
			t.Errorf("code %d out %q err %s", code, out, errs)
		}
	})
	t.Run("missing tools exit 2", func(t *testing.T) {
		for tool, files := range map[string]map[string]string{
			"npm":  {"package.json": pj},
			"pnpm": {"package.json": pj, "pnpm-lock.yaml": "x"},
			"yarn": {"package.json": pj, "yarn.lock": "x"},
		} {
			env := newLtsEnv(t, false)
			if err := os.Remove(filepath.Join(env.bin, tool)); err != nil {
				t.Fatal(err)
			}
			out, _, code := env.run(t, files)
			if code != 2 || out != "" {
				t.Errorf("%s: code %d out %q", tool, code, out)
			}
		}
	})
	t.Run("package.json without dependencies needs no tool", func(t *testing.T) {
		env := newLtsEnv(t, false)
		_ = os.Remove(filepath.Join(env.bin, "npm"))
		_, _, code := env.run(t, map[string]string{"package.json": `{"engines":{"node":">=22"}}`})
		if code != 0 {
			t.Errorf("code %d", code)
		}
	})
}

func TestLtsRubygemsGolden(t *testing.T) {
	needTools(t, "jq")
	run := func(cur, constraint, latestBody string) ([]string, error) {
		g := `{"ecosystem":"gem","dir":".","path":"Gemfile.lock","package":"p","current":"` + cur + `","constraint":"` + constraint + `"}`
		gems := writeTemp(t, "gems.jsonl", g+"\n")
		latest := writeTemp(t, "latest.json", `{"p":`+latestBody+`}`)
		return ltsJQ(t, "rubygems.jq", "--slurpfile", "gems", gems, "--slurpfile", "latest", latest)
	}
	cases := []struct {
		name, cur, constraint, body string
		want                        string // substring of the record, or "" for none
	}{
		{"major", "6.1.7", "", `{"version":"7.1.3"}`, `"latest":"7.1.3","major":true,"blocked":false`},
		{"minor", "7.0.0", "", `{"version":"7.1.3"}`, `"major":false,"blocked":false`},
		{"equal", "7.1.3", "", `{"version":"7.1.3"}`, ""},
		{"lower latest", "7.2.0", "", `{"version":"7.1.3"}`, ""},
		{"numeric compare", "1.9.0", "", `{"version":"1.10.0"}`, `"latest":"1.10.0"`},
		{"blocked pessimistic patch", "7.0.1", "~> 7.0.0", `{"version":"7.1.3"}`, `"blocked":true`},
		{"not blocked pessimistic minor", "7.0.1", "~> 7.0", `{"version":"7.1.3"}`, `"blocked":false`},
		{"blocked pessimistic minor", "7.0.1", "~> 7.0", `{"version":"8.0.0"}`, `"blocked":true`},
		{"blocked exact", "7.0.1", "= 7.0.1", `{"version":"7.1.3"}`, `"blocked":true`},
		{"open constraint", "7.0.1", ">= 7.0", `{"version":"7.1.3"}`, `"blocked":false`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := run(c.cur, c.constraint, c.body)
			if err != nil {
				t.Fatal(err)
			}
			if c.want == "" {
				if len(got) != 0 {
					t.Errorf("want none, got %v", got)
				}
				return
			}
			if len(got) != 1 || !strings.Contains(got[0], c.want) {
				t.Errorf("got %v, want containing %s", got, c.want)
			}
		})
	}
	t.Run("bad response", func(t *testing.T) {
		for _, b := range []string{`{}`, `{"version":7}`, `{"version":"x; rm"}`, `null`, `[]`} {
			if _, err := run("1.0.0", "", b); err == nil {
				t.Errorf("want error for %s", b)
			}
		}
	})
	t.Run("severity and body", func(t *testing.T) {
		recs, err := run("6.1.7", "~> 6.1.0", `{"version":"7.1.3"}`)
		if err != nil || len(recs) != 1 {
			t.Fatalf("%v %v", recs, err)
		}
		in := writeTemp(t, "deps.jsonl", recs[0]+"\n")
		got, err := ltsJQ(t, "outdated.jq", "--slurpfile", "deps", in)
		if err != nil || len(got) != 1 || !strings.Contains(got[0], `"severity":"medium"`) || !strings.Contains(got[0], "constraint blocks") ||
			!strings.Contains(got[0], `"title":"p 6.1.7 → 7.1.3 (Gemfile.lock)"`) {
			t.Errorf("%v %v", got, err)
		}
	})
}

// pyRecord builds the one-line manifest record pymanifest.jq reads.
func pyRecord(t *testing.T, kind, path, field string, body any) string {
	t.Helper()
	b, err := json.Marshal(map[string]any{"kind": kind, "dir": ".", "path": path, field: body})
	if err != nil {
		t.Fatal(err)
	}
	return writeTemp(t, "in.json", string(b)+"\n")
}

func TestLtsPymanifestGolden(t *testing.T) {
	needTools(t, "jq")
	rec := func(pkg, c string) string {
		return `{"ecosystem":"pypi","dir":".","path":"P","package":"` + pkg + `","constraint":"` + c + `"}`
	}
	cases := []struct {
		name, kind string
		text       string
		json       string
		want       []string
	}{
		{"requirements edge cases", "requirements", "# c\nRequests[security]>=2.0,<3 ; python_version<\"3.9\"\nPyYAML==6.0\n-r other.txt\n-e .\nfoo @ https://x/y.whl\nbar\nFoo_Bar.baz~=1.2 \\\n  --hash=sha256:ab\n--index-url https://pypi.org/simple/\n./local\n", "",
			[]string{rec("requests", ">=2.0,<3"), rec("pyyaml", "==6.0"),
				`{"skip":"P: option \"-r other.txt\" is not followed"}`, `{"skip":"P: editable requirement \"-e .\""}`,
				`{"skip":"P: URL or path requirement \"foo @ https://x/y.whl\""}`, rec("bar", ""),
				rec("foo-bar-baz", "~=1.2"), `{"skip":"P: URL or path requirement \"./local\""}`}},
		{"pep621 groups", "pyproject", "", `{"project":{"dependencies":["requests>=2.31","Flask[async]>=2.0.3,<3 ; python_version >= '3.8'"],"optional-dependencies":{"web":["django>=4.2,<5"]}},"dependency-groups":{"dev":["pytest>=7",{"include-group":"web"}]},"tool":{"uv":{"dev-dependencies":["ruff>=0.1"],"sources":{"internal":{"git":"https://x"}}},"pdm":{"dev-dependencies":{"test":["mock>=4"]}}}}`,
			[]string{rec("requests", ">=2.31"), rec("flask", ">=2.0.3,<3"), rec("django", ">=4.2,<5"), rec("pytest", ">=7"), rec("ruff", ">=0.1"), rec("mock", ">=4")}},
		{"uv git source skipped", "pyproject", "", `{"project":{"dependencies":["internal>=1","requests>=2"]},"tool":{"uv":{"sources":{"internal":{"git":"https://x"}}}}}`,
			[]string{`{"skip":"P: internal comes from a git/path source"}`, rec("requests", ">=2")}},
		{"poetry", "pyproject", "", `{"tool":{"poetry":{"dependencies":{"python":"^3.10","requests":"^2.28","Flask":{"version":"~2.0","extras":["a"]},"internal":{"git":"https://x"},"nov":{"extras":["a"]},"star":"*"},"group":{"dev":{"dependencies":{"django":"4.2.1"}}},"dev-dependencies":{"pytest":">=7, <9"}}}}`,
			[]string{rec("flask", "~2.0"), `{"skip":"P: internal comes from a git/path/url source"}`, `{"skip":"P: nov has no version constraint"}`, rec("requests", "^2.28"), rec("star", ""), rec("pytest", ">=7,<9"), rec("django", "==4.2.1")}},
		{"pipfile", "pipfile", "", `{"packages":{"requests":"==2.0.0","flask":"*","PyYAML":{"version":">=5.4"},"internal":{"git":"https://x"}},"dev-packages":{"django":">=4.2,<5"}}`,
			[]string{rec("pyyaml", ">=5.4"), rec("flask", ""), `{"skip":"P: internal comes from a git/path/url source"}`, rec("requests", "==2.0.0"), rec("django", ">=4.2,<5")}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var in string
			if c.kind == "requirements" {
				in = pyRecord(t, c.kind, "P", "text", c.text)
			} else {
				var j any
				if err := json.Unmarshal([]byte(c.json), &j); err != nil {
					t.Fatal(err)
				}
				in = pyRecord(t, c.kind, "P", "json", j)
			}
			got, err := ltsJQ(t, "pymanifest.jq", "--slurpfile", "in", in)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Join(got, "\n") != strings.Join(c.want, "\n") {
				t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(c.want, "\n"))
			}
		})
	}
	failures := []struct {
		name, kind, text string
		json             any
	}{
		{"private index-url", "requirements", "--index-url https://pkgs.example.com/simple\nrequests==1\n", nil},
		{"private extra index", "requirements", "--extra-index-url=https://pkgs.example.com/simple\n", nil},
		{"unparsable requirement", "requirements", "requests >> 1\n", nil},
		{"private poetry source", "pyproject", "", map[string]any{"tool": map[string]any{"poetry": map[string]any{"source": []any{map[string]any{"name": "x", "url": "https://pkgs.example.com/simple"}}}}}},
		{"private uv index", "pyproject", "", map[string]any{"tool": map[string]any{"uv": map[string]any{"index": []any{map[string]any{"url": "https://pkgs.example.com/simple"}}}}}},
		{"private pipfile source", "pipfile", "", map[string]any{"source": []any{map[string]any{"url": "https://pkgs.example.com/simple"}}}},
	}
	for _, c := range failures {
		t.Run(c.name, func(t *testing.T) {
			var in string
			if c.kind == "requirements" {
				in = pyRecord(t, c.kind, "P", "text", c.text)
			} else {
				in = pyRecord(t, c.kind, "P", "json", c.json)
			}
			if _, err := ltsJQ(t, "pymanifest.jq", "--slurpfile", "in", in); err == nil {
				t.Fatal("want error")
			}
		})
	}
	t.Run("pypi.org index is fine", func(t *testing.T) {
		in := pyRecord(t, "pipfile", "P", "json", map[string]any{"source": []any{map[string]any{"url": "https://pypi.org/simple"}}})
		got, err := ltsJQ(t, "pymanifest.jq", "--slurpfile", "in", in)
		if err != nil || len(got) != 0 {
			t.Errorf("%v %v", got, err)
		}
	})
}

func TestLtsPylockGolden(t *testing.T) {
	needTools(t, "jq", "yq")
	cases := []struct {
		file, kind, want string
	}{
		{"poetry/poetry.lock", "toml", `{"requests":"2.28.1","flask":"2.0.3","django":"4.2.1","urllib3":"1.26.0"}`},
		{"uv/uv.lock", "toml", `{"pyyaml":"5.4.1","requests":"2.28.1","urllib3":"1.26.0"}`},
		{"pdm/pdm.lock", "toml", `{"flask":"2.3.3","django":"4.2.1","werkzeug":"2.0.0"}`},
		{"pipfile/Pipfile.lock", "pipfile", `{"flask":"2.3.3","requests":"2.0.0","urllib3":"1.26.0","django":"4.2.1"}`},
	}
	for _, c := range cases {
		t.Run(c.file, func(t *testing.T) {
			src := filepath.Join("testdata", "lts", "python", c.file)
			if c.kind == "toml" {
				out, err := exec.Command("yq", "-p", "toml", "-o", "json", ".", src).Output()
				if err != nil {
					t.Fatal(err)
				}
				src = writeTemp(t, "lock.json", string(out))
			}
			got, err := ltsJQ(t, "pylock.jq", "--arg", "kind", c.kind, "--slurpfile", "in", src)
			if err != nil || len(got) != 1 || got[0] != c.want {
				t.Errorf("got %v %v, want %s", got, err, c.want)
			}
		})
	}
	t.Run("bad shape", func(t *testing.T) {
		in := writeTemp(t, "l.json", "[1]\n")
		if _, err := ltsJQ(t, "pylock.jq", "--arg", "kind", "toml", "--slurpfile", "in", in); err == nil {
			t.Error("want error")
		}
	})
}

func TestLtsPypiGolden(t *testing.T) {
	needTools(t, "jq")
	rel := func(yanked ...bool) string {
		var fs []string
		for _, y := range yanked {
			fs = append(fs, fmt.Sprintf(`{"yanked":%v}`, y))
		}
		return "[" + strings.Join(fs, ",") + "]"
	}
	// Synthetic answer: 5.0rc1 is a pre-release, 4.2.1 the newest final, 4.3.0
	// has only yanked files, 4.2.2 is partly yanked, 4.4.0+local is local, 4.5.0
	// has no files and 5.0.dev1 is a dev release.
	syn := `{"releases":{"3.2":` + rel(false) + `,"4.2.1":` + rel(false) + `,"4.2.2":` + rel(true, false) + `,"4.3.0":` + rel(true, true) + `,"4.4.0+local":` + rel(false) + `,"4.5.0":[],"5.0rc1":` + rel(false) + `,"5.0.dev1":` + rel(false) + `}}`
	run := func(deps string, bodies string) ([]string, error) {
		d := writeTemp(t, "deps.jsonl", deps+"\n")
		p := writeTemp(t, "pypi.json", bodies)
		return ltsJQ(t, "pypi.jq", "--slurpfile", "deps", d, "--slurpfile", "pypi", p)
	}
	dep := func(c, locked string) string {
		l := "null"
		if locked != "" {
			l = `"` + locked + `"`
		}
		return `{"ecosystem":"pypi","dir":"a","path":"a/requirements.txt","package":"syn","constraint":"` + c + `","locked":` + l + `}`
	}
	cases := []struct {
		name, dep, want string // want: substring of the record, "" for none
	}{
		{"pre-release, yanked, local and empty releases ignored", dep("==3.2", ""), `"current":"3.2","latest":"4.2.2","major":true,"blocked":true,"note":null`},
		{"up to date", dep("==4.2.2", ""), ""},
		{"lock beats range", dep(">=3.2", "4.2.1"), `"current":"4.2.1","latest":"4.2.2","major":false,"blocked":false,"note":null`},
		{"range lower bound noted", dep(">=3.2", ""), `"current":"3.2","latest":"4.2.2","major":true,"blocked":false,"note":"There is no lockfile or`},
		{"caret blocks", dep("^3.2", "3.2"), `"blocked":true`},
		{"caret allows", dep("^4.0", "4.2.1"), `"blocked":false`},
		{"tilde blocks", dep("~4.1", "4.1.0"), `"blocked":true`},
		{"compatible release", dep("~=4.2.0", "4.2.1"), `"blocked":false`},
		{"wildcard pin blocks", dep("==3.*", "3.2"), `"blocked":true`},
		{"not equal", dep("!=4.2.2", "4.2.1"), `"blocked":true`},
		{"or range not evaluated", dep("^3 || ^4", "3.2"), `"blocked":false`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := run(c.dep, `{"syn":`+syn+`}`)
			if err != nil {
				t.Fatal(err)
			}
			if c.want == "" {
				if len(got) != 0 {
					t.Errorf("want none, got %v", got)
				}
				return
			}
			if len(got) != 1 || !strings.Contains(got[0], c.want) {
				t.Errorf("got %v, want containing %s", got, c.want)
			}
		})
	}
	t.Run("only yanked newest is ignored with real data", func(t *testing.T) {
		// recorded: requests 2.32.0 and 2.32.1 are fully yanked, 2.34.0.dev1 is a dev release.
		b, _ := os.ReadFile(filepath.Join("testdata", "lts", "pypi", "requests.json"))
		d := strings.Replace(dep("==2.32.0", ""), `"package":"syn"`, `"package":"requests"`, 1)
		got, err := run(d, `{"requests":`+string(b)+`}`)
		if err != nil || len(got) != 1 || !strings.Contains(got[0], `"current":"2.32.0","latest":"2.34.2"`) {
			t.Errorf("%v %v", got, err)
		}
		if got, err := run(strings.Replace(d, "2.32.0", "2.34.2", 1), `{"requests":`+string(b)+`}`); err != nil || len(got) != 0 {
			t.Errorf("up to date: %v %v", got, err)
		}
	})
	t.Run("django new major and rc ignored", func(t *testing.T) {
		b, _ := os.ReadFile(filepath.Join("testdata", "lts", "pypi", "django.json"))
		d := strings.Replace(dep("", "6.0.9"), `"package":"syn"`, `"package":"django"`, 1)
		got, err := run(d, `{"django":`+string(b)+`}`)
		if err != nil || len(got) != 1 || !strings.Contains(got[0], `"latest":"6.1.4","major":false`) {
			t.Errorf("%v %v", got, err)
		}
	})
	t.Run("one record per directory and package", func(t *testing.T) {
		two := dep("==3.2", "") + "\n" + strings.Replace(dep(">=3.2", "3.2"), "a/requirements.txt", "a/pyproject.toml", 1)
		got, err := run(two, `{"syn":`+syn+`}`)
		if err != nil || len(got) != 1 || !strings.Contains(got[0], `"path":"a/requirements.txt"`) {
			t.Errorf("%v %v", got, err)
		}
	})
	t.Run("no version information is skipped", func(t *testing.T) {
		got, err := run(dep("", ""), `{"syn":`+syn+`}`)
		if err != nil || len(got) != 1 || !strings.Contains(got[0], `"skip":"a/requirements.txt: syn has no locked version`) {
			t.Errorf("%v %v", got, err)
		}
	})
	t.Run("fails closed", func(t *testing.T) {
		for name, bodies := range map[string]string{
			"missing answer":    `{}`,
			"no releases":       `{"syn":{"info":{}}}`,
			"all yanked":        `{"syn":{"releases":{"1.0":[{"yanked":true}]}}}`,
			"only pre-releases": `{"syn":{"releases":{"1.0rc1":[{"yanked":false}]}}}`,
		} {
			if _, err := run(dep("==1.0", ""), bodies); err == nil {
				t.Errorf("%s: want error", name)
			}
		}
		if _, err := run(dep("", "banana"), `{"syn":`+syn+`}`); err == nil {
			t.Error("unparsable current: want error")
		}
	})
	t.Run("severity and body", func(t *testing.T) {
		recs, err := run(dep(">=3.2", ""), `{"syn":`+syn+`}`)
		if err != nil || len(recs) != 1 {
			t.Fatalf("%v %v", recs, err)
		}
		in := writeTemp(t, "deps.jsonl", recs[0]+"\n")
		got, err := ltsJQ(t, "outdated.jq", "--slurpfile", "deps", in)
		if err != nil || len(got) != 1 || !strings.Contains(got[0], `"severity":"medium"`) || !strings.Contains(got[0], "lower bound of the declared range") ||
			!strings.Contains(got[0], `"title":"syn 3.2 → 4.2.2 (a/requirements.txt)"`) || !strings.Contains(got[0], `"fingerprint":"outdated:pypi:a:syn"`) ||
			!strings.Contains(got[0], `"group":"pypi:a"`) {
			t.Errorf("%v %v", got, err)
		}
	})
}

func TestLtsScanPython(t *testing.T) {
	needTools(t, "jq", "yq")
	py := func(p string) string {
		b, err := os.ReadFile(filepath.Join("testdata", "lts", "python", p))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	type fnd struct{ Severity, Title, Group, Body string }
	scan := func(t *testing.T, files map[string]string, extra ...string) (map[string]fnd, string) {
		t.Helper()
		out, errs, code := newLtsEnv(t, true).run(t, files, extra...)
		if code != 0 {
			t.Fatalf("code %d: %s", code, errs)
		}
		m := map[string]fnd{}
		for _, f := range decode(t, []byte(out)) {
			if f.Severity == "high" {
				t.Errorf("high severity: %s", f.Fingerprint)
			}
			m[f.Fingerprint] = fnd{f.Severity, f.Title, f.Group, f.Body}
		}
		return m, errs
	}
	t.Run("requirements", func(t *testing.T) {
		log := filepath.Join(t.TempDir(), "curl.log")
		got, errs := scan(t, map[string]string{"app/requirements.txt": py("req/requirements.txt")}, "CURL_LOG="+log)
		// requests 2.0.0 -> minor (same major, pinned), flask and django are lower-bound majors, pyyaml is current.
		if len(got) != 3 {
			t.Fatalf("got %v", got)
		}
		r := got["outdated:pypi:app:requests"]
		if r.Severity != "low" || !strings.HasPrefix(r.Title, "requests 2.0.0 → 2.34.2 (app/requirements.txt)") || r.Group != "pypi:app" || !strings.Contains(r.Body, "constraint blocks") {
			t.Errorf("requests: %+v", r)
		}
		if d := got["outdated:pypi:app:django"]; d.Severity != "medium" || !strings.Contains(d.Body, "lower bound") {
			t.Errorf("django: %+v", d)
		}
		if f := got["outdated:pypi:app:flask"]; f.Severity != "medium" || !strings.Contains(f.Body, "constraint blocks") {
			t.Errorf("flask: %+v", f)
		}
		if !strings.Contains(errs, `option "-r other.txt"`) {
			t.Errorf("stderr: %s", errs)
		}
		b, _ := os.ReadFile(log)
		for _, u := range []string{"https://pypi.org/pypi/requests/json", "https://pypi.org/pypi/django/json", "https://pypi.org/pypi/flask/json", "https://pypi.org/pypi/pyyaml/json"} {
			if !strings.Contains(string(b), u+"\n") {
				t.Errorf("curl log lacks %s: %s", u, b)
			}
		}
	})
	t.Run("lockfile projects", func(t *testing.T) {
		got, _ := scan(t, map[string]string{
			"poetry/pyproject.toml": py("poetry/pyproject.toml"), "poetry/poetry.lock": py("poetry/poetry.lock"),
			"uv/pyproject.toml": py("uv/pyproject.toml"), "uv/uv.lock": py("uv/uv.lock"),
			"pdm/pyproject.toml": py("pdm/pyproject.toml"), "pdm/pdm.lock": py("pdm/pdm.lock"),
			"pipfile/Pipfile": py("pipfile/Pipfile"), "pipfile/Pipfile.lock": py("pipfile/Pipfile.lock"),
			"pep621/pyproject.toml": py("pep621/pyproject.toml"),
		})
		for _, fp := range []string{
			"outdated:pypi:poetry:requests", "outdated:pypi:poetry:flask", "outdated:pypi:poetry:django",
			"outdated:pypi:uv:requests", "outdated:pypi:uv:pyyaml",
			"outdated:pypi:pdm:flask", "outdated:pypi:pdm:django",
			"outdated:pypi:pipfile:requests", "outdated:pypi:pipfile:flask", "outdated:pypi:pipfile:django", "outdated:pypi:pipfile:pyyaml",
			"outdated:pypi:pep621:requests", "outdated:pypi:pep621:flask", "outdated:pypi:pep621:django",
		} {
			if _, ok := got[fp]; !ok {
				t.Errorf("missing %s (got %v)", fp, got)
			}
		}
		for fp := range got {
			for _, bad := range []string{"urllib3", "werkzeug", "internal", "pytest"} {
				if strings.HasSuffix(fp, ":"+bad) {
					t.Errorf("unexpected %s", fp)
				}
			}
		}
		if f := got["outdated:pypi:poetry:requests"]; f.Severity != "low" || !strings.HasPrefix(f.Title, "requests 2.28.1 → 2.34.2 ") || strings.Contains(f.Body, "lower bound") {
			t.Errorf("poetry requests: %+v", f)
		}
		if f := got["outdated:pypi:poetry:flask"]; f.Severity != "medium" || !strings.Contains(f.Body, "constraint blocks") || !strings.HasPrefix(f.Title, "flask 2.0.3 → 3.1.3 ") {
			t.Errorf("poetry flask: %+v", f)
		}
		if f := got["outdated:pypi:uv:pyyaml"]; !strings.HasPrefix(f.Title, "pyyaml 5.4.1 → 6.0.4 ") || f.Severity != "medium" {
			t.Errorf("uv pyyaml: %+v", f)
		}
		if f := got["outdated:pypi:pipfile:flask"]; !strings.HasPrefix(f.Title, "flask 2.3.3 → 3.1.3 ") {
			t.Errorf("pipfile flask (constraint *): %+v", f)
		}
	})
	t.Run("skipped directories and nothing outdated", func(t *testing.T) {
		out, _, code := newLtsEnv(t, true).run(t, map[string]string{
			"vendor/requirements.txt": "requests==2.0.0\n", "node_modules/x/requirements.txt": "requests==2.0.0\n",
			"testdata/requirements.txt": "requests==2.0.0\n", "requirements-dev.txt": "PyYAML==6.0.4\n",
		})
		if code != 0 || out != "" {
			t.Errorf("code %d out %q", code, out)
		}
	})
	failures := []struct {
		name  string
		files map[string]string
		extra []string
	}{
		{"pypi 404", map[string]string{"requirements.txt": "requests==2.0.0\n"}, []string{"CURL_404=requests"}},
		{"pypi 500", map[string]string{"requirements.txt": "requests==2.0.0\n"}, []string{"CURL_500=requests"}},
		{"pypi not json", map[string]string{"requirements.txt": "requests==2.0.0\n"}, []string{"CURL_BADJSON=requests"}},
		{"curl error", map[string]string{"requirements.txt": "requests==2.0.0\n"}, []string{"CURL_FAIL=1"}},
		{"unknown package", map[string]string{"requirements.txt": "no-such-package==1.0\n"}, nil},
		{"invalid package name", map[string]string{"pyproject.toml": "[project]\ndependencies = [\"a_b/../c==1\"]\n"}, nil},
		{"unparsable toml", map[string]string{"pyproject.toml": "[project\n"}, nil},
		{"unparsable lock", map[string]string{"pyproject.toml": py("uv/pyproject.toml"), "uv.lock": "[[package\n"}, nil},
		{"private index", map[string]string{"requirements.txt": "--index-url https://pkgs.example.com/simple\nrequests==2.0.0\n"}, nil},
		{"private poetry source", map[string]string{"pyproject.toml": "[tool.poetry.dependencies]\nrequests = \"1\"\n[[tool.poetry.source]]\nname = \"p\"\nurl = \"https://pkgs.example.com/simple\"\n"}, nil},
	}
	for _, c := range failures {
		t.Run(c.name, func(t *testing.T) {
			out, _, code := newLtsEnv(t, true).run(t, c.files, c.extra...)
			if code != 1 || out != "" {
				t.Errorf("code %d (want 1), stdout %q", code, out)
			}
		})
	}
}

func TestLtsMavenGolden(t *testing.T) {
	needTools(t, "jq", "yq")
	run := func(t *testing.T, xml string) []string {
		t.Helper()
		x := writeTemp(t, "pom.xml", xml)
		j, err := exec.Command("yq", "-p", "xml", "-o", "json", ".", x).Output()
		if err != nil {
			t.Fatal(err)
		}
		in := writeTemp(t, "pom.json", string(j))
		got, err := ltsJQ(t, "maven.jq", "--arg", "dir", "d", "--arg", "path", "d/pom.xml", "--slurpfile", "in", in)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	dep := func(g, a, v string) string {
		return "<dependency><groupId>" + g + "</groupId><artifactId>" + a + "</artifactId>" + v + "</dependency>"
	}
	t.Run("literal, property and ignored sections", func(t *testing.T) {
		b, _ := os.ReadFile(filepath.Join("testdata", "lts", "java", "pom.xml"))
		got := run(t, string(b))
		want := []string{
			`{"ecosystem":"maven","dir":"d","path":"d/pom.xml","package":"com.google.guava:guava","current":"31.0-jre"}`,
			`{"ecosystem":"maven","dir":"d","path":"d/pom.xml","package":"org.apache.commons:commons-lang3","current":"3.12.0"}`,
			`{"ecosystem":"maven","dir":"d","path":"d/pom.xml","package":"org.slf4j:slf4j-api","current":"1.7.36"}`,
			`{"ecosystem":"maven","dir":"d","path":"d/pom.xml","package":"org.junit.jupiter:junit-jupiter","current":"5.10.0"}`,
		}
		if len(got) != 7 {
			t.Fatalf("got %v", got)
		}
		for i, w := range want {
			if got[i] != w {
				t.Errorf("line %d: %s, want %s", i, got[i], w)
			}
		}
		for i, s := range []string{"managed-by-bom has no version", "ranged version [1.0,2.0) is a range", "unknown-prop version ${not.defined} is not defined"} {
			if !strings.Contains(got[4+i], s) || !strings.Contains(got[4+i], `"skip"`) {
				t.Errorf("skip %d: %s", i, got[4+i])
			}
		}
	})
	t.Run("single dependency is an object", func(t *testing.T) {
		got := run(t, "<project><dependencies>"+dep("a", "b", "<version>1.10</version>")+"</dependencies></project>")
		if len(got) != 1 || !strings.Contains(got[0], `"package":"a:b","current":"1.10"`) {
			t.Errorf("got %v", got)
		}
	})
	t.Run("project properties and import scope", func(t *testing.T) {
		got := run(t, "<project><groupId>g</groupId><version>2.1</version><dependencies>"+
			dep("${project.groupId}", "b", "<version>${project.version}</version>")+
			dep("c", "d", "<version>1</version><scope>import</scope>")+"</dependencies></project>")
		if len(got) != 1 || !strings.Contains(got[0], `"package":"g:b","current":"2.1"`) {
			t.Errorf("got %v", got)
		}
	})
	t.Run("no dependencies", func(t *testing.T) {
		if got := run(t, "<project><artifactId>x</artifactId></project>"); len(got) != 0 {
			t.Errorf("got %v", got)
		}
	})
}

func TestLtsMavenlatestGolden(t *testing.T) {
	needTools(t, "jq")
	meta := func(rel string, vs ...string) string {
		v := ""
		for _, x := range vs {
			v += `"` + x + `",`
		}
		r := ""
		if rel != "" {
			r = `"release":"` + rel + `",`
		}
		return `{"metadata":{"versioning":{` + r + `"versions":{"version":[` + strings.TrimSuffix(v, ",") + `]}}}}`
	}
	run := func(cur string, m string) ([]string, error) {
		d := writeTemp(t, "deps.jsonl", `{"ecosystem":"maven","dir":".","path":"pom.xml","package":"g:a","current":"`+cur+`"}`+"\n")
		mp := writeTemp(t, "meta.json", `{"g:a":`+m+`}`)
		return ltsJQ(t, "mavenlatest.jq", "--slurpfile", "deps", d, "--slurpfile", "meta", mp)
	}
	latest := func(t *testing.T, cur, m string) (string, bool) {
		t.Helper()
		got, err := run(cur, m)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) == 0 {
			return "", false
		}
		var r struct {
			Latest string
			Major  bool
		}
		if err := json.Unmarshal([]byte(got[0]), &r); err != nil {
			t.Fatal(err)
		}
		return r.Latest, r.Major
	}
	t.Run("pre-release release element is ignored", func(t *testing.T) {
		l, major := latest(t, "4.0.0", meta("5.0.0-RC1", "4.9.1", "5.0.0-M2", "5.0.0-SNAPSHOT", "5.0.0-RC1", "4.2.0"))
		if l != "4.9.1" || major {
			t.Errorf("latest %q major %v", l, major)
		}
	})
	t.Run("numeric order, not list order", func(t *testing.T) {
		l, _ := latest(t, "1.0", meta("", "1.10", "1.9", "1.2"))
		if l != "1.10" {
			t.Errorf("latest %q", l)
		}
	})
	t.Run("jre and Final are stable", func(t *testing.T) {
		if l, _ := latest(t, "31.0-jre", meta("33.0-jre", "33.0-jre")); l != "33.0-jre" {
			t.Errorf("latest %q", l)
		}
		if l, _ := latest(t, "1.0.0.Final", meta("", "1.0.0.Final", "1.0.1.Final")); l != "1.0.1.Final" {
			t.Errorf("latest %q", l)
		}
	})
	t.Run("major and current", func(t *testing.T) {
		if l, major := latest(t, "1.7.36", meta("2.0.9", "2.0.9")); l != "2.0.9" || !major {
			t.Errorf("latest %q major %v", l, major)
		}
		if l, major := latest(t, "2.0.9", meta("2.0.9", "2.0.9")); l != "" || major {
			t.Errorf("current at latest gave %q", l)
		}
		if l, _ := latest(t, "3.0", meta("2.0.9", "2.0.9")); l != "" {
			t.Errorf("current above latest gave %q", l)
		}
		if l, _ := latest(t, "2.0.9", meta("2.0.9", "2.0.9")); l != "" {
			t.Errorf("got %q", l)
		}
	})
	t.Run("errors", func(t *testing.T) {
		if _, err := run("1.0", meta("2.0-beta1", "2.0-beta1", "2.0-rc1", "1.1-SNAPSHOT")); err == nil {
			t.Error("pre-release only metadata: no error")
		}
		if _, err := run("1.0", `{"metadata":{"groupId":"g"}}`); err == nil {
			t.Error("missing versioning: no error")
		}
	})
	t.Run("skip records pass through", func(t *testing.T) {
		d := writeTemp(t, "deps.jsonl", `{"skip":"x"}`+"\n")
		mp := writeTemp(t, "meta.json", `{}`)
		got, err := ltsJQ(t, "mavenlatest.jq", "--slurpfile", "deps", d, "--slurpfile", "meta", mp)
		if err != nil || len(got) != 1 || got[0] != `{"skip":"x"}` {
			t.Errorf("got %v, %v", got, err)
		}
	})
}

func TestLtsGradleGolden(t *testing.T) {
	needTools(t, "jq", "yq")
	jv := func(p string) string {
		b, err := os.ReadFile(filepath.Join("testdata", "lts", "java", p))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	t.Run("catalog", func(t *testing.T) {
		x := writeTemp(t, "libs.versions.toml", jv("gradle/libs.versions.toml"))
		j, err := exec.Command("yq", "-p", "toml", "-o", "json", ".", x).Output()
		if err != nil {
			t.Fatal(err)
		}
		in := writeTemp(t, "c.json", string(j))
		got, err := ltsJQ(t, "gradle.jq", "--arg", "dir", ".", "--arg", "path", "gradle/libs.versions.toml", "--slurpfile", "in", in)
		if err != nil {
			t.Fatal(err)
		}
		all := strings.Join(got, "\n")
		for _, w := range []string{
			`"package":"com.google.guava:guava","current":"31.0-jre"`,
			`"package":"org.apache.commons:commons-lang3","current":"3.12.0"`,
			`"package":"org.slf4j:slf4j-api","current":"1.7.36"`,
			`"package":"org.junit.jupiter:junit-jupiter","current":"5.10.0"`,
			`org.example:managed has no literal version`,
			`org.example:dynamic version 1.+ is dynamic`,
		} {
			if !strings.Contains(all, w) {
				t.Errorf("missing %s in %s", w, all)
			}
		}
		if len(got) != 6 || strings.Contains(all, "shadow") || strings.Contains(all, "logging") {
			t.Errorf("got %d lines: %s", len(got), all)
		}
	})
	script := func(t *testing.T, text string) string {
		t.Helper()
		got, err := ltsJQ(t, "gradlescript.jq", "--arg", "dir", ".", "--arg", "path", "build.gradle.kts", "--rawfile", "text", writeTemp(t, "b", text))
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(got, "\n")
	}
	t.Run("kotlin script", func(t *testing.T) {
		all := script(t, jv("build.gradle.kts"))
		for _, w := range []string{
			`"package":"org.apache.commons:commons-lang3","current":"3.12.0"`,
			`"package":"com.google.guava:guava","current":"31.0-jre"`,
			`libs.junit.jupiter is not a literal`, `project(\":core\") is not a literal`, `platform(\"org.example:bom:1.0\") is not a literal`,
			`org.example:dynamic version $exampleVersion is dynamic`, `org.example:latest version + is dynamic`,
		} {
			if !strings.Contains(all, w) {
				t.Errorf("missing %s in %s", w, all)
			}
		}
		if strings.Contains(all, "commented.out") || strings.Contains(all, "not parsed") {
			t.Errorf("unexpected: %s", all)
		}
	})
	t.Run("dynamic-only script is not parsed", func(t *testing.T) {
		all := script(t, jv("dynamic.gradle"))
		if !strings.Contains(all, "Gradle script not parsed") || strings.Contains(all, `"package"`) {
			t.Errorf("got %s", all)
		}
	})
}

func TestLtsScanJava(t *testing.T) {
	needTools(t, "jq", "yq")
	jv := func(p string) string {
		b, err := os.ReadFile(filepath.Join("testdata", "lts", "java", p))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	type fnd struct{ Severity, Title, Group, Body string }
	scan := func(t *testing.T, files map[string]string, extra ...string) (map[string]fnd, string) {
		t.Helper()
		out, errs, code := newLtsEnv(t, true).run(t, files, extra...)
		if code != 0 {
			t.Fatalf("code %d: %s", code, errs)
		}
		m := map[string]fnd{}
		for _, f := range decode(t, []byte(out)) {
			if f.Severity == "high" {
				t.Errorf("high severity: %s", f.Fingerprint)
			}
			m[f.Fingerprint] = fnd{f.Severity, f.Title, f.Group, f.Body}
		}
		return m, errs
	}
	t.Run("pom", func(t *testing.T) {
		log := filepath.Join(t.TempDir(), "curl.log")
		got, errs := scan(t, map[string]string{"pom.xml": jv("pom.xml")}, "CURL_LOG="+log)
		if len(got) != 4 {
			t.Fatalf("got %v", got)
		}
		g := got["outdated:maven:.:com.google.guava:guava"]
		if g.Severity != "medium" || g.Group != "maven:." || g.Title != "com.google.guava:guava 31.0-jre → 33.8.0-jre (pom.xml)" {
			t.Errorf("guava: %+v", g)
		}
		if s := got["outdated:maven:.:org.slf4j:slf4j-api"]; s.Severity != "medium" || !strings.HasPrefix(s.Title, "org.slf4j:slf4j-api 1.7.36 → 2.0.") {
			t.Errorf("slf4j (alpha must be ignored): %+v", s)
		}
		if j := got["outdated:maven:.:org.junit.jupiter:junit-jupiter"]; j.Severity != "medium" || strings.Contains(j.Title, "M1") {
			t.Errorf("junit (milestone must be ignored): %+v", j)
		}
		if !strings.Contains(errs, "managed-by-bom has no version") || !strings.Contains(errs, "is a range") {
			t.Errorf("stderr: %s", errs)
		}
		b, _ := os.ReadFile(log)
		if n := strings.Count(string(b), "\n"); n != 4 {
			t.Errorf("want 4 requests, got %d: %s", n, b)
		}
		if !strings.Contains(string(b), "https://repo1.maven.org/maven2/com/google/guava/guava/maven-metadata.xml\n") {
			t.Errorf("curl log: %s", b)
		}
	})
	t.Run("nested pom, catalog and scripts", func(t *testing.T) {
		got, _ := scan(t, map[string]string{
			"svc/api/pom.xml":               jv("pom.xml"),
			"app/gradle/libs.versions.toml": jv("gradle/libs.versions.toml"),
			"app/build.gradle.kts":          jv("build.gradle.kts"),
			"app/dynamic.gradle":            jv("dynamic.gradle"),
			"app/gradlew":                   "#!/bin/sh\nexit 9\n",
			"vendor/pom.xml":                jv("pom.xml"),
			"node_modules/x/pom.xml":        jv("pom.xml"),
			"testdata/pom.xml":              jv("pom.xml"),
		})
		g := got["outdated:maven:svc/api:com.google.guava:guava"]
		if !strings.HasSuffix(g.Title, "(svc/api/pom.xml)") || g.Group != "maven:svc/api" {
			t.Errorf("nested pom: %+v", g)
		}
		c := got["outdated:gradle:app:com.google.guava:guava"]
		if !strings.HasSuffix(c.Title, "(app/gradle/libs.versions.toml)") || c.Group != "gradle:app" {
			t.Errorf("catalog: %+v", c)
		}
		for fp := range got {
			if !strings.HasPrefix(fp, "outdated:maven:svc/api:") && !strings.HasPrefix(fp, "outdated:gradle:app:") {
				t.Errorf("unexpected %s", fp)
			}
		}
		if len(got) != 8 {
			t.Errorf("want 8 findings, got %d: %v", len(got), got)
		}
	})
	t.Run("unparseable build script", func(t *testing.T) {
		got, errs := scan(t, map[string]string{"build.gradle": jv("dynamic.gradle")})
		if len(got) != 0 || !strings.Contains(errs, "Gradle script not parsed") {
			t.Errorf("got %v, stderr %s", got, errs)
		}
	})
	t.Run("mvn and gradle never run", func(t *testing.T) {
		e := newLtsEnv(t, true)
		marker := filepath.Join(t.TempDir(), "ran")
		for _, n := range []string{"mvn", "gradle", "gradlew"} {
			if err := os.WriteFile(filepath.Join(e.bin, n), []byte("#!/bin/sh\necho x >> "+marker+"\nexit 9\n"), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		_, errs, code := e.run(t, map[string]string{"pom.xml": jv("pom.xml"), "gradlew": "#!/bin/sh\ntouch " + marker + "\n", "build.gradle.kts": jv("build.gradle.kts")})
		if code != 0 {
			t.Fatalf("code %d: %s", code, errs)
		}
		if _, err := os.Stat(marker); err == nil {
			t.Error("a build tool was run")
		}
	})
	pom := jv("pom.xml")
	failures := []struct {
		name  string
		files map[string]string
		extra []string
	}{
		{"curl error", map[string]string{"pom.xml": pom}, []string{"CURL_FAIL=1"}},
		{"http 500", map[string]string{"pom.xml": pom}, []string{"CURL_500=guava"}},
		{"http 404", map[string]string{"pom.xml": pom}, []string{"CURL_404=guava"}},
		{"not xml", map[string]string{"pom.xml": pom}, []string{"CURL_BADJSON=guava"}},
		{"empty metadata", map[string]string{"pom.xml": pom}, []string{"CURL_EMPTY=guava"}},
		{"unknown artifact", map[string]string{"pom.xml": "<project><dependencies><dependency><groupId>a</groupId><artifactId>nope</artifactId><version>1.0</version></dependency></dependencies></project>"}, nil},
		{"malformed pom", map[string]string{"pom.xml": "not xml at all"}, nil},
		{"malformed catalog", map[string]string{"gradle/libs.versions.toml": "[libraries\n"}, nil},
		{"group with slash", map[string]string{"pom.xml": "<project><dependencies><dependency><groupId>a/b</groupId><artifactId>x</artifactId><version>1.0</version></dependency></dependencies></project>"}, nil},
		{"group with dotdot", map[string]string{"pom.xml": "<project><dependencies><dependency><groupId>a..b</groupId><artifactId>x</artifactId><version>1.0</version></dependency></dependencies></project>"}, nil},
	}
	for _, c := range failures {
		t.Run(c.name, func(t *testing.T) {
			log := filepath.Join(t.TempDir(), "curl.log")
			out, _, code := newLtsEnv(t, true).run(t, c.files, append(c.extra, "CURL_LOG="+log)...)
			if code != 1 || out != "" {
				t.Errorf("code %d (want 1), stdout %q", code, out)
			}
			if strings.HasPrefix(c.name, "group") {
				if b, _ := os.ReadFile(log); len(b) != 0 {
					t.Errorf("request made: %s", b)
				}
			}
		})
	}
	t.Run("pre-release only metadata", func(t *testing.T) {
		// slf4j-api's metadata is fine; a pom naming an artifact whose only
		// versions are pre-releases must fail. Build such metadata in a fixture dir.
		out, _, code := newLtsEnv(t, true).run(t, map[string]string{"pom.xml": "<project><dependencies><dependency><groupId>org.x</groupId><artifactId>prerel</artifactId><version>1.0</version></dependency></dependencies></project>"})
		if code != 1 || out != "" {
			t.Errorf("code %d, stdout %q", code, out)
		}
	})
	t.Run("yq missing", func(t *testing.T) {
		_, _, code := newLtsEnv(t, false).run(t, map[string]string{"pom.xml": pom})
		if code != 2 {
			t.Errorf("code %d, want 2", code)
		}
	})
}

// cargoDeps runs cargodeps.jq over a fixture manifest and optional lockfile.
func cargoDeps(t *testing.T, dir, path, manifest, lock string) ([]string, error) {
	t.Helper()
	toJSON := func(name string) string {
		if name == "" {
			return writeTemp(t, "lock.json", "{}")
		}
		out, err := exec.Command("yq", "-p", "toml", "-o", "json", ".", filepath.Join("testdata", "lts", "cargo", name)).Output()
		if err != nil {
			t.Fatal(err)
		}
		return writeTemp(t, name+".json", string(out))
	}
	return ltsJQ(t, "cargodeps.jq", "--arg", "dir", dir, "--arg", "path", path,
		"--slurpfile", "m", toJSON(manifest), "--slurpfile", "lock", toJSON(lock))
}

func TestLtsCargodepsGolden(t *testing.T) {
	needTools(t, "jq", "yq")
	got, err := cargoDeps(t, ".", "Cargo.toml", "single.Cargo.toml", "single.Cargo.lock")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		`{"dir":".","path":"Cargo.toml","package":"cc","req":"1.0","current":"1.0.80"}`,
		`{"skip":"Cargo.toml: skipping gitdep: path/git dependency"}`,
		`{"skip":"Cargo.toml: skipping libc: path/git dependency"}`,
		`{"skip":"Cargo.toml: skipping local: path/git dependency"}`,
		`{"dir":".","path":"Cargo.toml","package":"log","req":"0.4","current":"0.4.35"}`,
		`{"dir":".","path":"Cargo.toml","package":"rand","req":"0.8","current":"0.8.5"}`,
		`{"dir":".","path":"Cargo.toml","package":"serde","req":"1.0","current":"1.0.100"}`,
		`{"dir":".","path":"Cargo.toml","package":"tokio","req":"1.0","current":"1.54.2"}`,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s", strings.Join(got, "\n"))
	}
	// No lock: the requirement is the current version; workspace = true is dropped.
	got, err = cargoDeps(t, "crates/a", "crates/a/Cargo.toml", "member.Cargo.toml", "")
	if err != nil {
		t.Fatal(err)
	}
	j := strings.Join(got, "\n")
	for _, w := range []string{`"package":"rand","req":"0.7","current":"0.7"`, `"package":"cc","req":"=1.0.84","current":"1.0.84"`, `"package":"tokio","req":"1","current":"1"`, "skipping shared", "skipping gitdep"} {
		if !strings.Contains(j, w) {
			t.Errorf("missing %s in %s", w, j)
		}
	}
	if strings.Contains(j, `"package":"serde"`) {
		t.Errorf("workspace = true must be dropped: %s", j)
	}
	// Several 0.x versions in one lock: the requirement's minor picks the entry.
	got, err = cargoDeps(t, "crates/a", "crates/a/Cargo.toml", "member.Cargo.toml", "single.Cargo.lock")
	if err != nil || !strings.Contains(strings.Join(got, "\n"), `"package":"rand","req":"0.7","current":"0.7.3"`) {
		t.Errorf("0.x lock selection: %v %v", got, err)
	}
	got, err = cargoDeps(t, ".", "Cargo.toml", "workspace.Cargo.toml", "")
	if err != nil || len(got) != 3 || !strings.Contains(got[0], `"package":"log"`) {
		t.Errorf("workspace root: %v %v", got, err)
	}
	for _, f := range []string{"registry.Cargo.toml", "badname.Cargo.toml"} {
		if _, err := cargoDeps(t, ".", "Cargo.toml", f, ""); err == nil {
			t.Errorf("%s must fail", f)
		}
	}
}

func TestLtsCargoGolden(t *testing.T) {
	needTools(t, "jq")
	idx := map[string][]json.RawMessage{}
	for _, n := range []string{"serde", "rand", "log", "cc", "tokio"} {
		b, err := os.ReadFile(filepath.Join("testdata", "lts", "crates", n))
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			idx[n] = append(idx[n], json.RawMessage(l))
		}
	}
	ib, _ := json.Marshal(idx)
	ip := writeTemp(t, "idx.json", string(ib))
	run := func(pkg, req, cur string) ([]string, error) {
		d := writeTemp(t, "deps.jsonl", fmt.Sprintf(`{"dir":".","path":"Cargo.toml","package":%q,"req":%q,"current":%q}`+"\n", pkg, req, cur))
		return ltsJQ(t, "cargo.jq", "--slurpfile", "deps", d, "--slurpfile", "idx", ip)
	}
	for _, c := range []struct{ pkg, req, cur, want string }{
		// 1.0.229 is yanked: the latest release is 1.0.230.
		{"serde", "1.0", "1.0.100", `"latest":"1.0.230","major":false,"blocked":false`},
		{"serde", "0.9", "0.9.15", `"latest":"1.0.230","major":true,"blocked":true`},
		// 0.x: a new minor is a major; the 0.10.0-rc pre-releases are ignored.
		{"rand", "0.8", "0.8.5", `"latest":"0.10.5","major":true,"blocked":true`},
		{"rand", "0.10", "0.10.0", `"latest":"0.10.5","major":false,"blocked":false`},
		{"cc", "=1.0.84", "1.0.84", `"latest":"1.14.0","major":false,"blocked":true`},
		{"cc", "1.0", "1.0", `"latest":"1.14.0","major":false,"blocked":false`},
		{"tokio", "1", "1", `"latest":"1.54.2","major":false,"blocked":false`},
		{"tokio", ">=1, <2", "1.0.0", `"latest":"1.54.2","major":false,"blocked":false`},
		{"tokio", "~1.2", "1.2.0", `"blocked":true`},
		{"tokio", "weird?", "1.2.0", `"blocked":false`},
	} {
		got, err := run(c.pkg, c.req, c.cur)
		if err != nil || len(got) != 1 || !strings.Contains(got[0], c.want) {
			t.Errorf("%s %s: got %v, %v; want %s", c.pkg, c.req, got, err, c.want)
		}
	}
	if got, err := run("log", "0.4", "0.4.35"); err != nil || len(got) != 0 {
		t.Errorf("up to date: %v %v", got, err)
	}
	if _, err := run("unknown", "1", "1.0.0"); err == nil {
		t.Error("a crate missing from the index must fail")
	}
	// Synthetic: 1.x -> 2.x is major; 0.0.x patch bump is major; only yanked or pre-release fails.
	syn := writeTemp(t, "syn.json", `{"a":[{"vers":"2.0.0","yanked":false},{"vers":"3.0.0","yanked":true},{"vers":"4.0.0-beta.1","yanked":false}],
	  "b":[{"vers":"0.0.4","yanked":false}],"c":[{"vers":"1.0.0-rc.1","yanked":false}]}`)
	for _, c := range []struct{ pkg, cur, want string }{
		{"a", "1.5.0", `"latest":"2.0.0","major":true`}, {"b", "0.0.3", `"latest":"0.0.4","major":true`}, {"c", "0.1.0", ""},
	} {
		d := writeTemp(t, "d.jsonl", fmt.Sprintf(`{"dir":".","path":"Cargo.toml","package":%q,"req":"*","current":%q}`+"\n", c.pkg, c.cur))
		got, err := ltsJQ(t, "cargo.jq", "--slurpfile", "deps", d, "--slurpfile", "idx", syn)
		if c.want == "" {
			if err == nil {
				t.Errorf("%s: want an error, got %v", c.pkg, got)
			}
			continue
		}
		if err != nil || len(got) != 1 || !strings.Contains(got[0], c.want) {
			t.Errorf("%s: %v %v", c.pkg, got, err)
		}
	}
	skip := writeTemp(t, "skip.jsonl", `{"skip":"x: skipping y"}`+"\n")
	if got, err := ltsJQ(t, "cargo.jq", "--slurpfile", "deps", skip, "--slurpfile", "idx", ip); err != nil || len(got) != 1 {
		t.Errorf("skip passthrough: %v %v", got, err)
	}
}

func TestLtsScanRust(t *testing.T) {
	needTools(t, "jq", "yq")
	cg := func(p string) string {
		b, err := os.ReadFile(filepath.Join("testdata", "lts", "cargo", p))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	type fnd struct{ Severity, Title, Group, Body string }
	scan := func(t *testing.T, files map[string]string, extra ...string) (map[string]fnd, string) {
		t.Helper()
		out, errs, code := newLtsEnv(t, true).run(t, files, extra...)
		if code != 0 {
			t.Fatalf("code %d: %s", code, errs)
		}
		m := map[string]fnd{}
		for _, f := range decode(t, []byte(out)) {
			if f.Severity == "high" {
				t.Errorf("high severity: %s", f.Fingerprint)
			}
			m[f.Fingerprint] = fnd{f.Severity, f.Title, f.Group, f.Body}
		}
		return m, errs
	}
	t.Run("single crate", func(t *testing.T) {
		log := filepath.Join(t.TempDir(), "curl.log")
		got, errs := scan(t, map[string]string{"Cargo.toml": cg("single.Cargo.toml"), "Cargo.lock": cg("single.Cargo.lock")}, "CURL_LOG="+log)
		if len(got) != 3 {
			t.Fatalf("got %v", got)
		}
		if s := got["outdated:cargo:.:serde"]; s.Severity != "low" || s.Group != "cargo:." || s.Title != "serde 1.0.100 → 1.0.230 (Cargo.toml)" {
			t.Errorf("serde: %+v", s)
		}
		if r := got["outdated:cargo:.:rand"]; r.Severity != "medium" || !strings.Contains(r.Body, "blocks") {
			t.Errorf("rand: %+v", r)
		}
		if !strings.Contains(errs, "skipping local") || !strings.Contains(errs, "skipping gitdep") {
			t.Errorf("stderr: %s", errs)
		}
		b, _ := os.ReadFile(log)
		for _, u := range []string{"https://index.crates.io/se/rd/serde\n", "https://index.crates.io/3/l/log\n", "https://index.crates.io/2/cc\n", "https://index.crates.io/ra/nd/rand\n", "https://index.crates.io/to/ki/tokio\n"} {
			if !strings.Contains(string(b), u) {
				t.Errorf("missing request %s in %s", u, b)
			}
		}
	})
	t.Run("workspace", func(t *testing.T) {
		log := filepath.Join(t.TempDir(), "curl.log")
		got, _ := scan(t, map[string]string{
			"Cargo.toml":            cg("workspace.Cargo.toml"),
			"Cargo.lock":            cg("single.Cargo.lock"),
			"crates/a/Cargo.toml":   cg("member.Cargo.toml"),
			"vendor/x/Cargo.toml":   cg("registry.Cargo.toml"),
			"testdata/x/Cargo.toml": cg("registry.Cargo.toml"),
		}, "CURL_LOG="+log)
		for _, fp := range []string{"outdated:cargo:.:serde", "outdated:cargo:crates/a:rand", "outdated:cargo:crates/a:cc"} {
			if _, ok := got[fp]; !ok {
				t.Errorf("missing %s in %v", fp, got)
			}
		}
		if _, ok := got["outdated:cargo:crates/a:serde"]; ok {
			t.Error("workspace = true must not produce a finding")
		}
		if g := got["outdated:cargo:crates/a:rand"]; g.Group != "cargo:crates/a" || g.Severity != "medium" || g.Title != "rand 0.7.3 → 0.10.5 (crates/a/Cargo.toml)" {
			t.Errorf("member rand: %+v", g)
		}
		b, _ := os.ReadFile(log)
		if n := strings.Count(string(b), "/serde\n"); n != 1 {
			t.Errorf("serde fetched %d times", n)
		}
	})
	fails := []struct {
		name  string
		files map[string]string
		extra []string
	}{
		{"index 404", map[string]string{"Cargo.toml": cg("single.Cargo.toml")}, []string{"CURL_404=serde"}},
		{"index 500", map[string]string{"Cargo.toml": cg("single.Cargo.toml")}, []string{"CURL_500=serde"}},
		{"curl fails", map[string]string{"Cargo.toml": cg("single.Cargo.toml")}, []string{"CURL_FAIL=1"}},
		{"bad index body", map[string]string{"Cargo.toml": cg("single.Cargo.toml")}, []string{"CURL_BADJSON=log"}},
		{"unparsable manifest", map[string]string{"Cargo.toml": "[dependencies\nx = \n"}, nil},
		{"alternate registry", map[string]string{"Cargo.toml": cg("registry.Cargo.toml")}, nil},
		{"invalid crate name", map[string]string{"Cargo.toml": cg("badname.Cargo.toml")}, nil},
	}
	for _, c := range fails {
		t.Run(c.name, func(t *testing.T) {
			out, errs, code := newLtsEnv(t, true).run(t, c.files, c.extra...)
			if code != 1 || out != "" {
				t.Errorf("code %d, stdout %q, stderr %s", code, out, errs)
			}
		})
	}
	t.Run("missing yq", func(t *testing.T) {
		out, _, code := newLtsEnv(t, false).run(t, map[string]string{"Cargo.toml": cg("single.Cargo.toml")})
		if code != 2 || out != "" {
			t.Errorf("code %d, stdout %q", code, out)
		}
	})
}

func TestLtsComposerGolden(t *testing.T) {
	needTools(t, "jq")
	b, err := os.ReadFile(filepath.Join("testdata", "lts", "composer", "laravel.outdated.json"))
	if err != nil {
		t.Fatal(err)
	}
	run := func(in string) ([]string, error) {
		return ltsJQ(t, "composer.jq", "--arg", "dir", ".", "--arg", "path", "composer.json", "--slurpfile", "co", writeTemp(t, "co.json", in))
	}
	got, err := run(string(b))
	if err != nil || len(got) != 3 {
		t.Fatalf("laravel fixture: %v %v", got, err)
	}
	for i, w := range []string{
		`"package":"guzzlehttp/guzzle","current":"7.18.0","latest":"8.7.0","major":true,"blocked":true`,
		`"package":"laravel/framework","current":"v10.50.5","latest":"v13.46.0","major":true,"blocked":true`,
		`"package":"monolog/monolog","current":"3.0.0","latest":"3.13.0","major":false,"blocked":false`,
	} {
		if !strings.Contains(got[i], w) || !strings.Contains(got[i], `"ecosystem":"composer"`) {
			t.Errorf("record %d: %s", i, got[i])
		}
	}
	rec := func(name, ver, lat, status string) string {
		return fmt.Sprintf(`{"locked":[{"name":%q,"version":%q,"latest":%q,"latest-status":%q}]}`, name, ver, lat, status)
	}
	for _, n := range []string{"php", "hhvm", "ext-json", "lib-curl", "composer-plugin-api"} {
		if got, err := run(rec(n, "8.1.0", "8.4.0", "semver-safe-update")); err != nil || len(got) != 0 {
			t.Errorf("platform %s: %v %v", n, got, err)
		}
	}
	if got, err := run(rec("a/b", "1.0.0", "1.0.0", "up-to-date")); err != nil || len(got) != 0 {
		t.Errorf("up to date: %v %v", got, err)
	}
	if got, err := run(rec("a/b", "dev-main", "2.0.0", "update-possible")); err != nil || len(got) != 1 || !strings.Contains(got[0], `"major":false`) {
		t.Errorf("dev-main: %v %v", got, err)
	}
	if got, err := run(rec("a/b", "v1.2.0", "v2.0.0", "update-possible")); err != nil || len(got) != 1 || !strings.Contains(got[0], `"major":true`) {
		t.Errorf("v prefix: %v %v", got, err)
	}
	if got, err := run(rec("a/b", "1.2.0", "1.3.0", "semver-safe-update")); err != nil || len(got) != 1 || !strings.Contains(got[0], `"major":false,"blocked":false`) {
		t.Errorf("minor: %v %v", got, err)
	}
	if _, err := run(`{"locked":[{"name":"a/b","version":"1.0.0","abandoned":true}]}`); err == nil {
		t.Error("a record without latest must fail")
	}
	if got, err := run(`{"locked":[]}`); err != nil || len(got) != 0 {
		t.Errorf("empty: %v %v", got, err)
	}
}

func TestLtsComposerPackagist(t *testing.T) {
	needTools(t, "jq")
	run := func(pk, name, constraint string) ([]string, error) {
		return ltsJQ(t, "composer-packagist.jq", "--arg", "dir", ".", "--arg", "path", "composer.json", "--arg", "name", name,
			"--arg", "constraint", constraint, "--slurpfile", "pk", writeTemp(t, "pk.json", pk))
	}
	pk := `{"packages":{"a/b":[{"version":"12.0.0-beta1","version_normalized":"12.0.0.0-beta1"},{"version":"dev-main","version_normalized":"dev-main"},
	  {"version":"11.3.0","version_normalized":"11.3.0.0"},{"version":"10.5.0","version_normalized":"10.5.0.0"}]}}`
	got, err := run(pk, "a/b", "^10.2")
	if err != nil || len(got) != 1 || !strings.Contains(got[0], `"current":"10.2","latest":"11.3.0","major":true,"blocked":true`) {
		t.Errorf("^10.2: %v %v", got, err)
	}
	if got, err := run(pk, "a/b", "~10.2|^11.0"); err != nil || len(got) != 1 || !strings.Contains(got[0], `"major":true`) {
		t.Errorf("alternatives: %v %v", got, err)
	}
	if got, err := run(pk, "a/b", "^11.3"); err != nil || len(got) != 0 {
		t.Errorf("current: %v %v", got, err)
	}
	if got, err := run(pk, "a/b", "11.0.*"); err != nil || len(got) != 1 || !strings.Contains(got[0], `"major":false`) {
		t.Errorf("minor: %v %v", got, err)
	}
	for _, c := range []string{"*", "dev-main", "@dev"} {
		if got, err := run(pk, "a/b", c); err != nil || len(got) != 1 || !strings.Contains(got[0], `"skip":"composer: skip a/b`) {
			t.Errorf("%s: %v %v", c, got, err)
		}
	}
	if _, err := run(`{"packages":{}}`, "a/b", "^1.0"); err == nil {
		t.Error("a response without the package must fail")
	}
	if _, err := run(`{"packages":{"a/b":[]}}`, "a/b", "^1.0"); err == nil {
		t.Error("an empty response must fail")
	}
	if _, err := run(`{"packages":{"a/b":[{"version":"1.0.0-RC1","version_normalized":"1.0.0.0-RC1"}]}}`, "a/b", "^1.0"); err == nil {
		t.Error("only pre-releases must fail")
	}
	// The recorded Laravel response: v13.46.0 is the newest stable.
	b, err := os.ReadFile(filepath.Join("testdata", "lts", "composer", "packagist", "laravel__framework.json"))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := run(string(b), "laravel/framework", "^10.0"); err != nil || len(got) != 1 || !strings.Contains(got[0], `"latest":"v13.46.0"`) {
		t.Errorf("fixture: %v %v", got, err)
	}
}

func TestLtsScanComposer(t *testing.T) {
	needTools(t, "jq")
	const manifest = `{"require":{"php":"^8.1","ext-json":"*","laravel/framework":"^10.0","monolog/monolog":"~3.0.0"},"require-dev":{"mockery/mockery":"^1.0"}}`
	type fnd struct{ Severity, Title, Group string }
	scan := func(t *testing.T, e *ltsEnv, files map[string]string, extra ...string) (map[string]fnd, string) {
		t.Helper()
		out, errs, code := e.run(t, files, extra...)
		if code != 0 {
			t.Fatalf("code %d: %s", code, errs)
		}
		m := map[string]fnd{}
		for _, f := range decode(t, []byte(out)) {
			if f.Severity == "high" {
				t.Errorf("high severity: %s", f.Fingerprint)
			}
			m[f.Fingerprint] = fnd{f.Severity, f.Title, f.Group}
		}
		return m, errs
	}
	t.Run("outdated composer", func(t *testing.T) {
		envlog := filepath.Join(t.TempDir(), "composer.log")
		curlLog := filepath.Join(t.TempDir(), "curl.log")
		got, _ := scan(t, newLtsEnv(t, false), map[string]string{
			"composer.json":            manifest,
			"composer.lock":            `{"packages":[]}`,
			"svc/web/composer.json":    manifest,
			"svc/web/composer.lock":    `{"packages":[]}`,
			"vendor/x/composer.json":   manifest,
			"vendor/x/composer.lock":   `{}`,
			"testdata/x/composer.json": manifest,
		}, "COMPOSER_ENVLOG="+envlog, "CURL_LOG="+curlLog, "COMPOSER_AUTH=secret", "COMPOSER_MIRROR_PATH_REPOS=1")
		if len(got) != 6 {
			t.Fatalf("got %v", got)
		}
		if g := got["outdated:composer:.:laravel/framework"]; g.Severity != "medium" || g.Group != "composer:." || g.Title != "laravel/framework v10.50.5 → v13.46.0 (composer.json)" {
			t.Errorf("laravel: %+v", g)
		}
		if g := got["outdated:composer:svc/web:monolog/monolog"]; g.Severity != "low" || g.Title != "monolog/monolog 3.0.0 → 3.13.0 (svc/web/composer.json)" {
			t.Errorf("monolog: %+v", g)
		}
		b, _ := os.ReadFile(envlog)
		lines := strings.Split(strings.TrimSpace(string(b)), "\n")
		if len(lines) != 2 {
			t.Fatalf("composer calls: %s", b)
		}
		for _, l := range lines {
			f := strings.SplitN(l, "|", 6)
			if !strings.Contains(f[0], "ard-lts.") || !strings.Contains(f[1], "ard-lts.") || f[2] != "" || f[3] != "" {
				t.Errorf("composer env: %s", l)
			}
			for _, a := range []string{"--no-plugins", "--no-scripts", "--locked", "--direct"} {
				if !strings.Contains(f[5], a) {
					t.Errorf("composer args lack %s: %s", a, l)
				}
			}
		}
		if c, _ := os.ReadFile(curlLog); strings.Contains(string(c), "packagist") {
			t.Errorf("curl used with a lockfile: %s", c)
		}
	})
	t.Run("without lockfile", func(t *testing.T) {
		e := newLtsEnv(t, false)
		for _, n := range []string{"composer", "php"} {
			if err := os.Remove(filepath.Join(e.bin, n)); err != nil {
				t.Fatal(err)
			}
		}
		log := filepath.Join(t.TempDir(), "curl.log")
		got, _ := scan(t, e, map[string]string{"composer.json": manifest}, "CURL_LOG="+log)
		if len(got) != 3 {
			t.Fatalf("got %v", got)
		}
		if g := got["outdated:composer:.:laravel/framework"]; g.Severity != "medium" || g.Title != "laravel/framework 10.0 → v13.46.0 (composer.json)" {
			t.Errorf("laravel: %+v", g)
		}
		if g := got["outdated:composer:.:monolog/monolog"]; g.Severity != "low" {
			t.Errorf("monolog: %+v", g)
		}
		b, _ := os.ReadFile(log)
		for _, p := range []string{"laravel/framework", "monolog/monolog", "mockery/mockery"} {
			if !strings.Contains(string(b), "https://repo.packagist.org/p2/"+p+".json\n") {
				t.Errorf("missing request for %s: %s", p, b)
			}
		}
		if strings.Contains(string(b), "ext-json") || strings.Contains(string(b), "/php.json") {
			t.Errorf("platform requirement requested: %s", b)
		}
	})
	t.Run("require-dev only and empty", func(t *testing.T) {
		got, _ := scan(t, newLtsEnv(t, false), map[string]string{"composer.json": `{"require-dev":{"monolog/monolog":"^2.0"}}`, "a/composer.json": `{}`})
		if len(got) != 1 {
			t.Errorf("got %v", got)
		}
	})
	t.Run("wildcard skipped", func(t *testing.T) {
		got, errs := scan(t, newLtsEnv(t, false), map[string]string{"composer.json": `{"require":{"monolog/monolog":"*"}}`})
		if len(got) != 0 || !strings.Contains(errs, "skip monolog/monolog") {
			t.Errorf("got %v: %s", got, errs)
		}
	})
	many := map[string]any{}
	for i := 0; i < 201; i++ {
		many[fmt.Sprintf("a/p%d", i)] = "^1.0"
	}
	mb, _ := json.Marshal(map[string]any{"require": many})
	fails := []struct {
		name  string
		files map[string]string
		extra []string
	}{
		{"composer exit 1", map[string]string{"composer.json": manifest, "composer.lock": "{}"}, []string{"COMPOSER_FAIL=1"}},
		{"composer bad output", map[string]string{"composer.json": manifest, "composer.lock": "{}"}, []string{"COMPOSER_BAD=1"}},
		{"invalid composer.json", map[string]string{"composer.json": "{nope"}, nil},
		{"composer.json not an object", map[string]string{"composer.json": "[]"}, nil},
		{"custom repository", map[string]string{"composer.json": `{"repositories":[{"type":"composer","url":"https://example.com"}],"require":{}}`, "composer.lock": "{}"}, nil},
		{"custom repository object", map[string]string{"composer.json": `{"repositories":{"x":{"type":"vcs","url":"https://example.com/x"}}}`}, nil},
		{"registry config", map[string]string{"composer.json": `{"config":{"cafile":"/x"}}`}, nil},
		{"packagist 404", map[string]string{"composer.json": manifest}, []string{"CURL_404=monolog/monolog"}},
		{"packagist 500", map[string]string{"composer.json": manifest}, []string{"CURL_500=monolog/monolog"}},
		{"curl fails", map[string]string{"composer.json": manifest}, []string{"CURL_FAIL=1"}},
		{"unknown package", map[string]string{"composer.json": `{"require":{"nobody/nothing":"^1.0"}}`}, nil},
		{"name with dots", map[string]string{"composer.json": `{"require":{"../etc":"^1.0"}}`}, nil},
		{"name with space", map[string]string{"composer.json": `{"require":{"a/b c":"^1.0"}}`}, nil},
		{"over 200 requirements", map[string]string{"composer.json": string(mb)}, nil},
	}
	for _, c := range fails {
		t.Run(c.name, func(t *testing.T) {
			out, errs, code := newLtsEnv(t, false).run(t, c.files, c.extra...)
			if code != 1 || out != "" {
				t.Errorf("code %d, stdout %q, stderr %s", code, out, errs)
			}
		})
	}
	t.Run("allowed repositories settings", func(t *testing.T) {
		got, _ := scan(t, newLtsEnv(t, false), map[string]string{"composer.json": `{"repositories":[{"packagist.org":false}],"config":{"sort-packages":true},"require":{"monolog/monolog":"^2.0"}}`})
		if len(got) != 1 {
			t.Errorf("got %v", got)
		}
	})
	t.Run("missing composer", func(t *testing.T) {
		e := newLtsEnv(t, false)
		if err := os.Remove(filepath.Join(e.bin, "composer")); err != nil {
			t.Fatal(err)
		}
		out, _, code := e.run(t, map[string]string{"composer.json": manifest, "composer.lock": "{}"})
		if code != 2 || out != "" {
			t.Errorf("code %d, stdout %q", code, out)
		}
	})
}

func nugetXML(t *testing.T, xml string) string {
	t.Helper()
	if _, err := exec.LookPath("yq"); err != nil {
		t.Skip("yq not available")
	}
	in := writeTemp(t, "in.xml", xml)
	out, err := exec.Command("yq", "-p=xml", "-o=json", ".", in).Output()
	if err != nil {
		t.Fatal(err)
	}
	return writeTemp(t, "m.json", string(out))
}

func nugetRecords(t *testing.T, path, xml string) ([]string, error) {
	t.Helper()
	m := nugetXML(t, xml)
	dir := filepath.Dir(path)
	return ltsJQ(t, "nuget.jq", "--arg", "dir", dir, "--arg", "path", path, "--slurpfile", "x", m)
}

func TestLtsNugetGolden(t *testing.T) {
	needTools(t, "jq", "yq")
	pkgs := func(lines []string) string {
		var out []string
		for _, l := range lines {
			var r struct{ Package, Current, Skip string }
			if err := json.Unmarshal([]byte(l), &r); err != nil {
				t.Fatal(err)
			}
			if r.Skip != "" {
				out = append(out, "skip")
			} else {
				out = append(out, r.Package+"="+r.Current)
			}
		}
		return strings.Join(out, ",")
	}
	cases := []struct {
		name, path, xml, want string
	}{
		{"attribute and child version", "app/App.csproj",
			"\ufeff<Project Sdk=\"Microsoft.NET.Sdk\" xmlns=\"http://schemas.microsoft.com/developer/msbuild/2003\"><ItemGroup><PackageReference Include=\"A.B\" Version=\"1.0.0\"/><PackageReference Include=\"C\"><Version>2.0.1</Version><PrivateAssets>all</PrivateAssets></PackageReference></ItemGroup></Project>",
			"A.B=1.0.0,C=2.0.1"},
		{"single reference object", "App.fsproj",
			`<Project><ItemGroup><PackageReference Include="Solo" Version="3.1"/></ItemGroup></Project>`, "Solo=3.1"},
		{"two item groups", "App.vbproj",
			`<Project><ItemGroup><PackageReference Include="A" Version="1.0"/></ItemGroup><ItemGroup><PackageReference Include="B" Version="2.0"/></ItemGroup></Project>`, "A=1.0,B=2.0"},
		{"central management props", "src/Directory.Packages.props",
			`<Project><PropertyGroup><ManagePackageVersionsCentrally>true</ManagePackageVersionsCentrally></PropertyGroup><ItemGroup><PackageVersion Include="X" Version="1.2.3"/><PackageVersion Include="Y" Version="4.0.0"/></ItemGroup></Project>`, "X=1.2.3,Y=4.0.0"},
		{"reference without version is not reported", "App.csproj",
			`<Project><ItemGroup><PackageReference Include="Central"/><PackageReference Include="Lit" Version="1.0"/></ItemGroup></Project>`, "Lit=1.0"},
		{"range lower bound", "App.csproj",
			`<Project><ItemGroup><PackageReference Include="R" Version="[1.0.0,2.0)"/></ItemGroup></Project>`, "R=1.0.0"},
		{"unusable versions are skipped", "App.csproj",
			`<Project><ItemGroup><PackageReference Include="P" Version="$(PVer)"/><PackageReference Include="F" Version="1.*"/><PackageReference Include="O" Version="(1.0,)"/><PackageReference Include="U" Version="(,2.0]"/></ItemGroup></Project>`, "skip,skip,skip,skip"},
		{"invalid ids are skipped", "App.csproj",
			`<Project><ItemGroup><PackageReference Include="../evil" Version="1.0"/><PackageReference Include="a/b" Version="1.0"/></ItemGroup></Project>`, "skip,skip"},
		{"duplicate ids keep the first", "App.csproj",
			`<Project><ItemGroup><PackageReference Include="Dup" Version="1.0"/><PackageReference Include="dup" Version="2.0"/></ItemGroup></Project>`, "Dup=1.0"},
		{"pre-release current", "App.csproj",
			`<Project><ItemGroup><PackageReference Include="Pre" Version="2.0.0-beta.1"/></ItemGroup></Project>`, "Pre=2.0.0-beta.1"},
		{"no item groups", "App.csproj", `<Project Sdk="Microsoft.NET.Sdk"/>`, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := nugetRecords(t, c.path, strings.ReplaceAll(c.xml, "\ufeff", "\uFEFF"))
			if err != nil {
				t.Fatal(err)
			}
			if g := pkgs(got); g != c.want {
				t.Errorf("got %s, want %s", g, c.want)
			}
		})
	}
	t.Run("dir and path", func(t *testing.T) {
		got, err := nugetRecords(t, "src/Directory.Packages.props", `<Project><ItemGroup><PackageVersion Include="X" Version="1.0"/></ItemGroup></Project>`)
		if err != nil || len(got) != 1 || got[0] != `{"ecosystem":"nuget","dir":"src","path":"src/Directory.Packages.props","package":"X","current":"1.0"}` {
			t.Errorf("%v %v", got, err)
		}
	})
	t.Run("non-object root fails", func(t *testing.T) {
		m := writeTemp(t, "m.json", `[1]`)
		if _, err := ltsJQ(t, "nuget.jq", "--arg", "dir", ".", "--arg", "path", "a.csproj", "--slurpfile", "x", m); err == nil {
			t.Error("want an error")
		}
	})

	// nugetlatest.jq against the recorded flat-container listings.
	idx := map[string]json.RawMessage{}
	for _, id := range []string{"newtonsoft.json", "serilog", "xunit"} {
		b, err := os.ReadFile(filepath.Join("testdata", "lts", "nuget", id+".json"))
		if err != nil {
			t.Fatal(err)
		}
		idx[id] = b
	}
	ib, _ := json.Marshal(idx)
	ip := writeTemp(t, "idx.json", string(ib))
	latest := func(t *testing.T, recs ...[2]string) ([]string, error) {
		var sb strings.Builder
		for _, r := range recs {
			fmt.Fprintf(&sb, `{"ecosystem":"nuget","dir":".","path":"a.csproj","package":%q,"current":%q}`+"\n", r[0], r[1])
		}
		return ltsJQ(t, "nugetlatest.jq", "--slurpfile", "recs", writeTemp(t, "r.jsonl", sb.String()), "--slurpfile", "idx", ip)
	}
	t.Run("latest and severity", func(t *testing.T) {
		got, err := latest(t, [2]string{"Newtonsoft.Json", "12.0.3"}, [2]string{"Serilog", "4.0.0"}, [2]string{"xunit", "2.9.3"})
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 2 ||
			!strings.Contains(got[0], `"latest":"13.0.4","major":true`) ||
			!strings.Contains(got[1], `"latest":"4.4.2","major":false`) {
			t.Errorf("%v", got)
		}
	})
	t.Run("pre-releases are not latest", func(t *testing.T) {
		got, err := latest(t, [2]string{"newtonsoft.json", "13.0.3"})
		if err != nil || len(got) != 1 || !strings.Contains(got[0], `"latest":"13.0.4"`) {
			t.Errorf("%v %v", got, err)
		}
	})
	t.Run("pre-release current of the latest core is current", func(t *testing.T) {
		got, err := latest(t, [2]string{"xunit", "2.9.3-rc.1"})
		if err != nil || len(got) != 0 {
			t.Errorf("%v %v", got, err)
		}
	})
	t.Run("unknown listing fails", func(t *testing.T) {
		if _, err := latest(t, [2]string{"nope", "1.0"}); err == nil {
			t.Error("want an error")
		}
	})
}

func TestLtsScanNuget(t *testing.T) {
	needTools(t, "jq", "yq")
	proj := func(refs ...string) string {
		return "<Project Sdk=\"Microsoft.NET.Sdk\"><ItemGroup>" + strings.Join(refs, "") + "</ItemGroup></Project>"
	}
	ref := func(id, v string) string { return `<PackageReference Include="` + id + `" Version="` + v + `"/>` }
	type fnd struct{ Severity, Title, Group string }
	scan := func(t *testing.T, files map[string]string, extra ...string) (map[string]fnd, string) {
		t.Helper()
		out, errs, code := newLtsEnv(t, true).run(t, files, extra...)
		if code != 0 {
			t.Fatalf("code %d: %s", code, errs)
		}
		m := map[string]fnd{}
		for _, f := range decode(t, []byte(out)) {
			if f.Severity == "high" {
				t.Errorf("high severity: %s", f.Fingerprint)
			}
			m[f.Fingerprint] = fnd{f.Severity, f.Title, f.Group}
		}
		return m, errs
	}
	t.Run("projects per directory", func(t *testing.T) {
		log := filepath.Join(t.TempDir(), "curl.log")
		got, _ := scan(t, map[string]string{
			"a/A.csproj":              proj(ref("Newtonsoft.Json", "12.0.3"), ref("Serilog", "4.4.2")),
			"b/B.fsproj":              proj(ref("Serilog", "4.0.0"), ref("xunit", "2.9.3")),
			"c/C.vbproj":              proj(ref("Newtonsoft.Json", "13.0.3")),
			"vendor/V.csproj":         proj(ref("Newtonsoft.Json", "1.0.0")),
			"node_modules/n/N.csproj": proj(ref("Newtonsoft.Json", "1.0.0")),
			"testdata/T.csproj":       proj(ref("Newtonsoft.Json", "1.0.0")),
			".git/G.csproj":           proj(ref("Newtonsoft.Json", "1.0.0")),
			"d/D.csproj":              proj(ref("xunit", "$(X)")),
		}, "CURL_LOG="+log)
		want := map[string]fnd{
			"outdated:nuget:a:Newtonsoft.Json": {"medium", "Newtonsoft.Json 12.0.3 → 13.0.4 (a/A.csproj)", "nuget:a"},
			"outdated:nuget:b:Serilog":         {"low", "Serilog 4.0.0 → 4.4.2 (b/B.fsproj)", "nuget:b"},
			"outdated:nuget:c:Newtonsoft.Json": {"low", "Newtonsoft.Json 13.0.3 → 13.0.4 (c/C.vbproj)", "nuget:c"},
		}
		if len(got) != len(want) {
			t.Fatalf("got %v", got)
		}
		for k, w := range want {
			if got[k] != w {
				t.Errorf("%s: got %v, want %v", k, got[k], w)
			}
		}
		b, _ := os.ReadFile(log)
		for _, id := range []string{"newtonsoft.json", "serilog", "xunit"} {
			u := "https://api.nuget.org/v3-flatcontainer/" + id + "/index.json"
			if n := strings.Count(string(b), u+"\n"); n != 1 {
				t.Errorf("%s requested %d times: %s", u, n, b)
			}
		}
	})
	t.Run("central package management", func(t *testing.T) {
		got, _ := scan(t, map[string]string{
			"Directory.Packages.props": `<Project><ItemGroup><PackageVersion Include="Newtonsoft.Json" Version="12.0.3"/></ItemGroup></Project>`,
			"src/App.csproj":           `<Project Sdk="Microsoft.NET.Sdk"><ItemGroup><PackageReference Include="Newtonsoft.Json"/></ItemGroup></Project>`,
		})
		f, ok := got["outdated:nuget:.:Newtonsoft.Json"]
		if len(got) != 1 || !ok || f.Title != "Newtonsoft.Json 12.0.3 → 13.0.4 (Directory.Packages.props)" || f.Group != "nuget:." {
			t.Errorf("%v", got)
		}
	})
	t.Run("skips are logged", func(t *testing.T) {
		got, errs := scan(t, map[string]string{"A.csproj": proj(ref("Serilog", "1.*"), ref("xunit", "2.9.3"))})
		if len(got) != 0 || !strings.Contains(errs, "nuget: skip Serilog") {
			t.Errorf("%v %s", got, errs)
		}
	})
	t.Run("no dotnet manifests: no nuget request", func(t *testing.T) {
		log := filepath.Join(t.TempDir(), "curl.log")
		scan(t, map[string]string{"Dockerfile": "FROM scratch\n"}, "CURL_LOG="+log)
		if b, _ := os.ReadFile(log); strings.Contains(string(b), "nuget") {
			t.Errorf("%s", b)
		}
	})
	t.Run("missing yq exits 2", func(t *testing.T) {
		out, errs, code := newLtsEnv(t, false).run(t, map[string]string{"A.csproj": proj(ref("Serilog", "4.0.0"))})
		if code != 2 || out != "" || !strings.Contains(errs, "yq not found") {
			t.Errorf("%d %q %s", code, out, errs)
		}
	})
	fail := []struct {
		name  string
		files map[string]string
		extra []string
	}{
		{"curl fails", map[string]string{"A.csproj": proj(ref("Serilog", "4.0.0"))}, []string{"CURL_FAIL=1"}},
		{"404", map[string]string{"A.csproj": proj(ref("Serilog", "4.0.0"))}, []string{"CURL_404=serilog"}},
		{"500", map[string]string{"A.csproj": proj(ref("Serilog", "4.0.0"))}, []string{"CURL_500=serilog"}},
		{"unknown package", map[string]string{"A.csproj": proj(ref("Private.Pkg", "1.0.0"))}, nil},
		{"not json", map[string]string{"A.csproj": proj(ref("Serilog", "4.0.0"))}, []string{"CURL_BADJSON=serilog"}},
		{"empty version list", map[string]string{"A.csproj": proj(ref("Serilog", "4.0.0"))}, []string{"CURL_EMPTY=serilog"}},
		{"malformed xml", map[string]string{"A.csproj": "<Project><ItemGroup>"}, nil},
		{"malformed props", map[string]string{"Directory.Packages.props": "not xml <"}, nil},
	}
	for _, c := range fail {
		t.Run("fails closed: "+c.name, func(t *testing.T) {
			out, errs, code := newLtsEnv(t, true).run(t, c.files, c.extra...)
			if code != 1 || out != "" {
				t.Errorf("code %d, stdout %q, stderr %s", code, out, errs)
			}
		})
	}
}
