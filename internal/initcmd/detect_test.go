package initcmd

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/albertcbrown/ard/internal/cli"
	"github.com/albertcbrown/ard/internal/config"
	"gopkg.in/yaml.v3"
)

func tree(kv ...string) fstest.MapFS {
	m := fstest.MapFS{}
	for i := 0; i < len(kv); i += 2 {
		m[kv[i]] = &fstest.MapFile{Data: []byte(kv[i+1]), Mode: 0o644}
	}
	return m
}

func TestDetect(t *testing.T) {
	for _, tc := range []struct {
		name  string
		tree  fstest.MapFS
		tests string
		found string
		goMod bool
	}{
		{"make test", tree("Makefile", "test:\n\techo\n"), "make test", "Makefile", false},
		{"make lint test", tree("Makefile", "lint:\n\ttrue\ntest:\n\ttrue\n"), "make lint test", "Makefile", false},
		{"make without test", tree("Makefile", "build:\n\ttrue\n"), "make test", "", false},
		{"go", tree("go.mod", "module x\n"), "go vet ./... && go test ./...", "go.mod", true},
		{"npm", tree("package.json", `{"scripts":{"test":"jest"}}`), "npm test", "package.json", false},
		{"npm no script", tree("package.json", `{"scripts":{}}`), "make test", "", false},
		{"npm malformed", tree("package.json", `{`), "make test", "", false},
		{"pyproject", tree("pyproject.toml", ""), "python -m pytest", "pyproject.toml", false},
		{"setup.cfg", tree("setup.cfg", ""), "python -m pytest", "setup.cfg", false},
		{"pytest.ini", tree("pytest.ini", ""), "python -m pytest", "pytest.ini", false},
		{"cargo", tree("Cargo.toml", ""), "cargo test", "Cargo.toml", false},
		{"nothing", tree("README.md", ""), "make test", "", false},
		{"makefile wins", tree("Makefile", "test:\n", "go.mod", "module x\n"), "make test", "Makefile", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := detect(tc.tree)
			if d.Tests != tc.tests || d.Found != tc.found || d.HasGoMod != tc.goMod {
				t.Fatalf("detect = %+v", d)
			}
		})
	}
}

func prep(t *testing.T, existing, root fstest.MapFS) Prepared {
	t.Helper()
	files, err := starter()
	if err != nil {
		t.Fatal(err)
	}
	return prepareFiles(files, existing, root)
}

func cfgOf(p Prepared) []byte {
	for _, f := range p.Files {
		if f.Path == ".ard/config.yaml" {
			return f.Data
		}
	}
	return nil
}

func TestPrepareRendersLoadableConfig(t *testing.T) {
	for _, tc := range []struct {
		name  string
		root  fstest.MapFS
		tests string
	}{
		{"go", tree("go.mod", "module x\n"), "go vet ./... && go test ./..."},
		{"py", tree("pytest.ini", ""), "python -m pytest"},
		{"none", tree(), "make test"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := prep(t, fstest.MapFS{}, tc.root)
			var c struct {
				Overrides map[string]struct {
					Tests string `yaml:"tests"`
				} `yaml:"overrides"`
			}
			if err := yaml.Unmarshal(cfgOf(p), &c); err != nil {
				t.Fatal(err)
			}
			if got := c.Overrides["workers/engineer"].Tests; got != tc.tests {
				t.Fatalf("tests = %q", got)
			}
			if undet := strings.Contains(string(cfgOf(p)), "could not detect a test command; set one"); undet != (tc.name == "none") {
				t.Fatalf("undetected comment = %v", undet)
			}
			merged, err := overlay(fstest.MapFS{}, p.Files)
			if err != nil {
				t.Fatal(err)
			}
			_, err = config.LoadFS(merged, "/x")
			if err != nil {
				t.Fatal(err)
			}
			hasLint := false
			for _, f := range p.Files {
				hasLint = hasLint || strings.HasPrefix(f.Path, ".ard/scanners/lint/")
			}
			if hasLint != (tc.name == "go") {
				t.Fatalf("lint present = %v, skipped %v", hasLint, p.Skipped)
			}
			if tc.name != "go" {
				if len(p.Skipped) != 3 || !strings.Contains(string(cfgOf(p)), "  # scanners/lint:") || !strings.Contains(string(cfgOf(p)), "no go.mod") {
					t.Fatalf("skipped %v\n%s", p.Skipped, cfgOf(p))
				}
			}
		})
	}
}

func TestPrepareRerunKeepsTests(t *testing.T) {
	first := prep(t, fstest.MapFS{}, tree("pytest.ini", ""))
	existing := fstest.MapFS{}
	for _, f := range first.Files {
		mode := fs.FileMode(0o644)
		if f.Exec {
			mode = 0o755
		}
		existing[f.Path] = &fstest.MapFile{Data: f.Data, Mode: mode}
	}
	lock := Lock{Files: map[string]string{}}
	for _, f := range first.Files {
		lock.Files[f.Path] = hashOf(f.Data)
	}
	// The tree now looks like a Go repo, yet tests must stay as written.
	again := prep(t, existing, tree("go.mod", "module x\n", "Makefile", "test:\n"))
	if !again.ConfigExisted || !strings.Contains(string(cfgOf(again)), "tests: python -m pytest,") {
		t.Fatalf("tests changed:\n%s", cfgOf(again))
	}
	// Go-only roles absent on main are now written, and the override uncommented.
	if len(again.Skipped) != 0 {
		t.Fatalf("skipped %v", again.Skipped)
	}
	// Same tree again: no op other than unchanged.
	same := prep(t, existing, tree("pytest.ini", ""))
	res, err := plan(existing, same.Files, lock, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range res.Ops {
		if o.Act == actCreate || o.Act == actEdited {
			t.Fatalf("%s: %s", o.File.Path, o.Act)
		}
	}
	// An edited config is left alone.
	existing[".ard/config.yaml"] = &fstest.MapFile{Data: []byte("overrides:\n  workers/engineer: { tests: ./ci.sh }\n"), Mode: 0o644}
	ed := prep(t, existing, tree("go.mod", "module x\n"))
	res, _ = plan(existing, ed.Files, lock, nil)
	for _, o := range res.Ops {
		if o.File.Path == ".ard/config.yaml" && o.Act != actEdited {
			t.Fatalf("config act = %s", o.Act)
		}
	}
	if !strings.Contains(string(cfgOf(ed)), "tests: ./ci.sh") {
		t.Fatalf("carried tests lost")
	}
}

func TestPrintDetected(t *testing.T) {
	var out strings.Builder
	e := &cli.Env{Stdout: &out}
	printDetected(e, Prepared{Det: Detected{Tests: "make test"}, Skipped: []string{"scanners/lint"}})
	for _, w := range []string{"warning: could not detect", "skipped scanners/lint: no go.mod"} {
		if !strings.Contains(out.String(), w) {
			t.Fatalf("missing %q in %q", w, out.String())
		}
	}
}

func TestWithoutSkipped(t *testing.T) {
	got := withoutSkipped(
		[]string{".ard/scanners/lint/role.md", ".ard/scanners/docs/x", ".ard/scanners/other/y"},
		[]string{"scanners/lint", "scanners/docs"})
	if len(got) != 1 || got[0] != ".ard/scanners/other/y" {
		t.Fatalf("got %v", got)
	}
}

func TestMakefileTargetRegexp(t *testing.T) {
	if makeTest.MatchString("test:= 1\n") || makeTest.MatchString("test\n:\n") {
		t.Fatal("matched a non-target")
	}
	if !makeTest.MatchString("x:\ntest :\n\tgo test\n") || !makeTest.MatchString("test:") {
		t.Fatal("missed a target")
	}
}
