package roles

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/albertcbrown/ard/internal/scanner"
)

var (
	docscanOnce sync.Once
	docscanBin  string
	docscanErr  error
	docscanDir  string
)

func goEnv() []string {
	return append(os.Environ(), "GOTOOLCHAIN=local", "GOPROXY=off", "GOFLAGS=", "GOWORK=off")
}

// buildDocscan builds scanners/docs/docscan.go once, from a temp dir so the
// repo's go.mod is not consulted, and vets it (go vet ./... skips ignore-tagged
// files).
func buildDocscan(t *testing.T) string {
	t.Helper()
	docscanOnce.Do(func() {
		src, err := filepath.Abs("scanners/docs/docscan.go")
		if err != nil {
			docscanErr = err
			return
		}
		docscanDir, err = os.MkdirTemp("", "docscan-test")
		if err != nil {
			docscanErr = err
			return
		}
		docscanBin = filepath.Join(docscanDir, "docscan")
		for _, args := range [][]string{{"build", "-o", docscanBin, src}, {"vet", src}} {
			cmd := exec.Command("go", args...)
			cmd.Dir = docscanDir
			cmd.Env = append(goEnv(), "GOCACHE="+filepath.Join(docscanDir, "cache"))
			if out, err := cmd.CombinedOutput(); err != nil {
				docscanErr = &exec.ExitError{Stderr: out}
				t.Logf("go %v: %s", args, out)
				return
			}
		}
	})
	if docscanErr != nil {
		t.Fatalf("building docscan: %v", docscanErr)
	}
	return docscanBin
}

func runDocscan(t *testing.T, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	cmd := exec.Command(buildDocscan(t), args...)
	var so, se bytes.Buffer
	cmd.Stdout, cmd.Stderr = &so, &se
	if err := cmd.Run(); err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatal(err)
		}
		code = ee.ExitCode()
	}
	return so.String(), se.String(), code
}

func fixtureArgs(c string) []string {
	args := []string{"-root", filepath.Join("testdata", "docs", c, "src")}
	if ex := filepath.Join("testdata", "docs", c, "exclude"); fileExists(ex) {
		args = append(args, "-exclude", ex)
	}
	return args
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestDocscanGolden(t *testing.T) {
	cases, err := os.ReadDir(filepath.Join("testdata", "docs"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		t.Run(c.Name(), func(t *testing.T) {
			out, se, code := runDocscan(t, fixtureArgs(c.Name())...)
			if code != 0 {
				t.Fatalf("exit %d: %s", code, se)
			}
			want := readFile(t, filepath.Join("testdata", "docs", c.Name(), "want.jsonl"))
			if out != want {
				t.Errorf("stdout differs from want.jsonl:\n got: %s\nwant: %s", out, want)
			}
			if _, err := scanner.DecodeFindings(strings.NewReader(out)); err != nil {
				t.Errorf("DecodeFindings: %v", err)
			}
		})
	}
}

func TestDocscanFailsClosed(t *testing.T) {
	write := func(t *testing.T, root, name, s string) string {
		t.Helper()
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	const bad = "package x\n\nfunc Undoc() {}\n"
	cases := []struct {
		name  string
		setup func(t *testing.T, root string) []string
		want  string
	}{
		{"syntax error", func(t *testing.T, root string) []string {
			write(t, root, "ok/a.go", bad)
			write(t, root, "broken/b.go", "package x\n\nfunc (\n")
			return nil
		}, "broken/b.go"},
		{"bad exclude glob", func(t *testing.T, root string) []string {
			write(t, root, "ok/a.go", bad)
			return []string{"-exclude", write(t, t.TempDir(), "exclude", "[\n")}
		}, "bad pattern"},
		{"unreadable file", func(t *testing.T, root string) []string {
			if os.Getuid() == 0 {
				t.Skip("root can read anything")
			}
			p := write(t, root, "ok/a.go", bad)
			if err := os.Chmod(p, 0); err != nil {
				t.Fatal(err)
			}
			return nil
		}, "ok/a.go"},
		{"control character in path", func(t *testing.T, root string) []string {
			write(t, root, "ok/a\x01b.go", bad)
			return nil
		}, "control character"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			extra := c.setup(t, root)
			out, se, code := runDocscan(t, append([]string{"-root", root}, extra...)...)
			if code == 0 || out != "" || !strings.Contains(se, c.want) {
				t.Fatalf("exit %d, stdout %q, stderr %q; want failure naming %q", code, out, se, c.want)
			}
		})
	}
}

func TestDocscanSkipsSymlinks(t *testing.T) {
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "o.go"), []byte("package o\n\nfunc Leak() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(outside, "d"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "d", "d.go"), []byte("package d\n\nfunc Leak2() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.Symlink(filepath.Join(outside, "o.go"), filepath.Join(root, "link.go")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := os.Symlink(filepath.Join(outside, "d"), filepath.Join(root, "linkdir")); err != nil {
		t.Fatal(err)
	}
	out, se, code := runDocscan(t, "-root", root)
	if code != 0 || out != "" {
		t.Fatalf("exit %d, stdout %q, stderr %q; want no findings", code, out, se)
	}
}

func TestDocscanDeterministic(t *testing.T) {
	args := []string{"-root", filepath.Join("testdata", "docs", "funcs_methods", "src")}
	a, _, _ := runDocscan(t, args...)
	b, _, _ := runDocscan(t, args...)
	if a == "" || a != b {
		t.Fatalf("runs differ or are empty:\n%s\n%s", a, b)
	}
	found, err := scanner.DecodeFindings(strings.NewReader(a))
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, f := range found {
		if seen[f.Fingerprint] {
			t.Errorf("duplicate fingerprint %s", f.Fingerprint)
		}
		seen[f.Fingerprint] = true
	}
}

func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func runDocsScript(t *testing.T, script, cwd string) (stdout, stderr string, code int) {
	t.Helper()
	cmd := exec.Command("sh", script)
	cmd.Dir = cwd
	cmd.Env = append(goEnv(), "TMPDIR="+t.TempDir(), "HOME=/nonexistent", "GOCACHE=", "GOMODCACHE=", "GOPATH=")
	var so, se bytes.Buffer
	cmd.Stdout, cmd.Stderr = &so, &se
	if err := cmd.Run(); err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatal(err)
		}
		code = ee.ExitCode()
	}
	return so.String(), se.String(), code
}

func TestDocsScanScript(t *testing.T) {
	script, err := filepath.Abs("scanners/docs/scan")
	if err != nil {
		t.Fatal(err)
	}
	repo := t.TempDir()
	copyTree(t, filepath.Join("testdata", "docs", "funcs_methods", "src"), repo)
	want := readFile(t, filepath.Join("testdata", "docs", "funcs_methods", "want.jsonl"))

	out, se, code := runDocsScript(t, script, repo)
	if code != 0 || out != want {
		t.Fatalf("exit %d\nstdout: %s\nwant: %s\nstderr: %s", code, out, want, se)
	}

	t.Run("exclude file", func(t *testing.T) {
		role := t.TempDir()
		copyTree(t, "scanners/docs", role)
		if err := os.WriteFile(filepath.Join(role, "exclude"), []byte("f/\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		out, se, code := runDocsScript(t, filepath.Join(role, "scan"), repo)
		if code != 0 || out != "" {
			t.Fatalf("exit %d, stdout %q, stderr %s", code, out, se)
		}
	})

	t.Run("syntax error", func(t *testing.T) {
		bad := t.TempDir()
		copyTree(t, repo, bad)
		if err := os.WriteFile(filepath.Join(bad, "f", "broken.go"), []byte("package f\n\nfunc (\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		out, se, code := runDocsScript(t, script, bad)
		if code != 1 || out != "" || !strings.Contains(se, "broken.go") {
			t.Fatalf("exit %d, stdout %q, stderr %s", code, out, se)
		}
	})
}

func TestDocsScanOnThisRepo(t *testing.T) {
	a, se, code := runDocscan(t, "-root", filepath.Join("..", ".."))
	if code != 0 {
		t.Fatalf("exit %d: %s", code, se)
	}
	b, _, _ := runDocscan(t, "-root", filepath.Join("..", ".."))
	if a != b {
		t.Error("runs differ")
	}
	found, err := scanner.DecodeFindings(strings.NewReader(a))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range found {
		for _, p := range f.Files {
			if strings.Contains(p, "testdata/") || strings.HasPrefix(p, ".ard/") {
				t.Errorf("finding %s names skipped path %s", f.Fingerprint, p)
			}
		}
	}
}

func TestMain(m *testing.M) {
	code := m.Run()
	if docscanDir != "" {
		_ = os.RemoveAll(docscanDir)
	}
	os.Exit(code)
}

func TestDocscanHostilePaths(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{"a`b", "x<img src=1>", "@octocat", "n<!--"} {
		dir := filepath.Join(root, d)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Skipf("directory name %q unsupported: %v", d, err)
		}
		if err := os.WriteFile(filepath.Join(dir, "p.go"), []byte("package p\n\nfunc Exported() {}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out, se, code := runDocscan(t, "-root", root)
	if code != 0 || out == "" {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out, se)
	}
	for _, ln := range strings.Split(strings.TrimSpace(out), "\n") {
		var f struct {
			Title, Body string
		}
		if err := json.Unmarshal([]byte(ln), &f); err != nil {
			t.Fatal(err)
		}
		for _, s := range []string{f.Title, f.Body} {
			if strings.ContainsAny(s, "<>") || strings.Contains(s, "@octocat") || strings.Contains(s, "<!--") {
				t.Errorf("live markup in %q", s)
			}
		}
		if strings.Contains(f.Title, "`") {
			t.Errorf("backtick in title %q", f.Title)
		}
	}
}

// TestDocscanFileGroups checks that a group key covers at most three files of
// one package, bucketed by the package's sorted files, and that fingerprints
// stay docs:<kind>:<dir>[:<symbol>] so open issues keep matching.
func TestDocscanFileGroups(t *testing.T) {
	out, se, code := runDocscan(t, fixtureArgs("file_buckets")...)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, se)
	}
	found, err := scanner.DecodeFindings(strings.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	group := map[string]string{}
	firstFiles := map[string]map[string]bool{}
	for _, f := range found {
		group[f.Fingerprint] = f.Group
		if firstFiles[f.Group] == nil {
			firstFiles[f.Group] = map[string]bool{}
		}
		firstFiles[f.Group][f.Files[0]] = true
	}
	for _, tc := range []struct {
		name        string
		fingerprint string
		group       string
	}{
		{"two files: one key", "docs:undoc:small:A", "small#0"},
		{"two files: one key, second file", "docs:undoc:small:B", "small#0"},
		{"package comment goes by firstPos", "docs:pkg:small", "small#0"},
		{"seven files: first bucket", "docs:undoc:seven:F3", "seven#0"},
		{"seven files: second bucket", "docs:undoc:seven:F4", "seven#1"},
		{"seven files: second bucket, last", "docs:undoc:seven:F6", "seven#1"},
		{"seven files: third bucket", "docs:undoc:seven:F7", "seven#2"},
		{"build-tagged twin goes by its first file", "docs:undoc:seven:Twin", "seven#0"},
		{"four files: first three share a key", "docs:undoc:four:C", "four#0"},
		{"four files: fourth file splits off", "docs:undoc:four:D", "four#1"},
		{"bucket counts files without findings", "docs:undoc:stable:D", "stable#1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := group[tc.fingerprint]
			if !ok {
				t.Fatalf("no finding with fingerprint %s (fingerprints must not change)", tc.fingerprint)
			}
			if got != tc.group {
				t.Errorf("group = %q, want %q", got, tc.group)
			}
		})
	}
	for g, files := range firstFiles {
		if len(files) > 3 {
			t.Errorf("group %s spans %d files: %v", g, len(files), files)
		}
	}
	if n := len(firstFiles); n != 7 {
		t.Errorf("%d groups, want 7 (small#0, seven#0..2, four#0..1, stable#1)", n)
	}
}
