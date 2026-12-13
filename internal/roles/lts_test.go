package roles

import (
	"bytes"
	"encoding/json"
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
