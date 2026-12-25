package initcmd

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"regexp"
	"strings"

	"github.com/albertcbrown/ard/internal/cli"
	"github.com/albertcbrown/ard/internal/committer"
	"gopkg.in/yaml.v3"
)

// maxMarker caps how much of a marker file detect reads.
const maxMarker = 1 << 20

// markerFiles are the repository root files detect reads. In --pr mode they
// are exported from main next to the .ard/ files.
func markerFiles() []string {
	return []string{"Makefile", "go.mod", "package.json", "pyproject.toml", "setup.cfg", "pytest.ini", "Cargo.toml"}
}

// goOnlyRoles are starter roles that only understand Go modules. For a
// tree without a root go.mod ard init does not write them.
var goOnlyRoles = []string{"scanners/lint", "scanners/missing-tests", "scanners/docs"}

// undetectedComment marks a config.yaml written without a detected test command.
const undetectedComment = "  # ard init could not detect a test command; set one"

// defaultTests is the starter's own value, and what stays when nothing is detected.
const (
	starterTests = "make lint test"
	fallbackTest = "make test"
)

// Detected is what ard init found in the repository root.
type Detected struct {
	Tests    string // the command for workers/engineer
	Found    string // the marker file it came from; "" when nothing was detected
	HasGoMod bool   // a go.mod at the root
}

var (
	makeTest = regexp.MustCompile(`(?m)^test[ \t]*:($|[^=])`)
	makeLint = regexp.MustCompile(`(?m)^lint[ \t]*:($|[^=])`)
)

// detect reads marker files at the root of tree; the first match wins. It
// never executes anything, and an unreadable or malformed file counts as
// absent.
func detect(tree fs.FS) Detected {
	d := Detected{Tests: fallbackTest, HasGoMod: exists(tree, "go.mod")}
	set := func(tests, found string) Detected { d.Tests, d.Found = tests, found; return d }
	if mk, ok := readMarker(tree, "Makefile"); ok && makeTest.Match(mk) {
		if makeLint.Match(mk) {
			return set("make lint test", "Makefile")
		}
		return set("make test", "Makefile")
	}
	if d.HasGoMod {
		return set("go vet ./... && go test ./...", "go.mod")
	}
	if pj, ok := readMarker(tree, "package.json"); ok {
		var v struct {
			Scripts map[string]any `json:"scripts"`
		}
		if json.Unmarshal(pj, &v) == nil {
			if _, ok := v.Scripts["test"]; ok {
				return set("npm test", "package.json")
			}
		}
	}
	for _, m := range []string{"pyproject.toml", "setup.cfg", "pytest.ini"} {
		if exists(tree, m) {
			return set("python -m pytest", m)
		}
	}
	if exists(tree, "Cargo.toml") {
		return set("cargo test", "Cargo.toml")
	}
	return d
}

func exists(tree fs.FS, name string) bool {
	fi, err := fs.Stat(tree, name)
	return err == nil && fi.Mode().IsRegular()
}

func readMarker(tree fs.FS, name string) ([]byte, bool) {
	if !exists(tree, name) {
		return nil, false
	}
	f, err := tree.Open(name)
	if err != nil {
		return nil, false
	}
	defer func() { _ = f.Close() }()
	b, err := io.ReadAll(io.LimitReader(f, maxMarker+1))
	if err != nil || len(b) > maxMarker {
		return nil, false
	}
	return b, true
}

// yamlScalar writes s as a YAML scalar inside a flow mapping.
func yamlScalar(s string) string {
	if strings.ContainsAny(s, `&:#,{}[]"'`) {
		b, _ := json.Marshal(s) // a JSON string is a valid YAML double-quoted scalar
		return string(b)
	}
	return s
}

// existingTests reads workers/engineer's tests from an existing config.yaml.
func existingTests(data []byte) (string, bool) {
	var c struct {
		Overrides map[string]struct {
			Tests *string `yaml:"tests"`
		} `yaml:"overrides"`
	}
	if yaml.Unmarshal(data, &c) != nil {
		return "", false
	}
	o, ok := c.Overrides["workers/engineer"]
	if !ok || o.Tests == nil {
		return "", false
	}
	return *o.Tests, true
}

// renderConfig fills the starter config.yaml: the tests command, a comment
// when none was detected, and the skipped roles' override lines commented out.
func renderConfig(data []byte, tests string, undetected bool, skip []string) []byte {
	lines := strings.Split(string(data), "\n")
	out := make([]string, 0, len(lines)+4)
	for _, l := range lines {
		switch {
		case strings.HasPrefix(l, "  workers/engineer:"):
			if undetected {
				out = append(out, undetectedComment)
			}
			l = strings.Replace(l, "tests: "+starterTests+",", "tests: "+yamlScalar(tests)+",", 1)
		default:
			for _, r := range skip {
				if strings.HasPrefix(l, "  "+r+":") {
					out = append(out, "  # skipped by ard init: no go.mod at the repository root (Go-only scanner)")
					l = "  # " + strings.TrimPrefix(l, "  ")
				}
			}
		}
		out = append(out, l)
	}
	return []byte(strings.Join(out, "\n"))
}

// Prepared is the starter rendered for one repository.
type Prepared struct {
	Files         []committer.InitFile
	Det           Detected
	Skipped       []string // Go-only roles not written
	ConfigExisted bool     // main already has config.yaml: tests is carried over, not detected
}

// prepareFiles renders files (from starter()) for the tree. existing is main's
// .ard tree; tree is the repository root. Detection runs only when main has
// no config.yaml; otherwise its tests value is carried over so a re-run never
// changes it. A Go-only role is skipped when the root has no go.mod and its
// directory is absent on main.
func prepareFiles(files []committer.InitFile, existing, tree fs.FS) Prepared {
	p := Prepared{Det: detect(tree)}
	cfgData, err := fs.ReadFile(existing, ".ard/config.yaml")
	p.ConfigExisted = err == nil
	tests, undetected := p.Det.Tests, p.Det.Found == ""
	if p.ConfigExisted {
		undetected = strings.Contains(string(cfgData), undetectedComment)
		tests = starterTests
		if t, ok := existingTests(cfgData); ok {
			tests = t
		}
	}
	if !p.Det.HasGoMod {
		for _, r := range goOnlyRoles {
			if _, err := fs.Stat(existing, ".ard/"+r); err != nil {
				p.Skipped = append(p.Skipped, r)
			}
		}
	}
	for _, f := range files {
		skip := false
		for _, r := range p.Skipped {
			skip = skip || strings.HasPrefix(f.Path, ".ard/"+r+"/")
		}
		if skip {
			continue
		}
		if f.Path == ".ard/config.yaml" {
			f.Data = renderConfig(f.Data, tests, undetected, p.Skipped)
		}
		p.Files = append(p.Files, f)
	}
	return p
}

// withoutSkipped removes lock entries of skipped roles from the dropped list.
func withoutSkipped(dropped, skipped []string) []string {
	var out []string
	for _, d := range dropped {
		keep := true
		for _, r := range skipped {
			keep = keep && !strings.HasPrefix(d, ".ard/"+r+"/")
		}
		if keep {
			out = append(out, d)
		}
	}
	return out
}

// printDetected says what init found and skipped.
func printDetected(e *cli.Env, p Prepared) {
	switch {
	case p.ConfigExisted:
		_, _ = fmt.Fprintln(e.Stdout, ".ard/config.yaml exists: tests left unchanged")
	case p.Det.Found != "":
		_, _ = fmt.Fprintf(e.Stdout, "detected: tests = %s (from %s)\n", p.Det.Tests, p.Det.Found)
	default:
		_, _ = fmt.Fprintf(e.Stdout, "warning: could not detect a test command; tests is %q, set workers/engineer tests in .ard/config.yaml\n", p.Det.Tests)
	}
	for _, r := range p.Skipped {
		_, _ = fmt.Fprintf(e.Stdout, "skipped %s: no go.mod found (Go-only scanner)\n", r)
	}
}
