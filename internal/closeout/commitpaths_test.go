package closeout

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/redact"
)

// stageCallers reports, per function in src, whether it calls stageFile and
// whether it also calls a redactor method (red.Log or red.Text).
func stageCallers(t *testing.T, name, src string) map[string]bool {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), name, src, 0)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{} // function -> redacts
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Body == nil || fd.Name.Name == "stageFile" {
			continue
		}
		stages, redacts := false, false
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			switch fn := c.Fun.(type) {
			case *ast.Ident:
				stages = stages || fn.Name == "stageFile"
			case *ast.SelectorExpr:
				if id, ok := fn.X.(*ast.Ident); ok && id.Name == "red" && (fn.Sel.Name == "Log" || fn.Sel.Name == "Text") {
					redacts = true
				}
			}
			return true
		})
		if stages {
			out[fd.Name.Name] = redacts
		}
	}
	return out
}

// noLogText are the stageFile callers that write no log-derived text: the
// usage file holds only counts and ids. A new caller must go through
// red.Log or red.Text (secrets, host paths, PII, scan), see issue 468's plan.
var noLogText = map[string]bool{"stageUsage": true}

func TestEveryCommitPathRedacts(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for fn, redacts := range stageCallers(t, name, string(b)) {
			seen++
			if !redacts && !noLogText[fn] {
				t.Errorf("%s: %s stages a file for commit without red.Log or red.Text; every commit path must redact", name, fn)
			}
		}
	}
	if seen < 3 {
		t.Errorf("found only %d stageFile callers; the checker is broken", seen)
	}
}

func TestCommitPathCheckerCatchesBypass(t *testing.T) {
	cases := []struct {
		name, src string
		want      map[string]bool
	}{
		{"redacted", "package p\nfunc a(red R){ red.Text(); stageFile() }", map[string]bool{"a": true}},
		{"log", "package p\nfunc a(red R){ red.Log(); stageFile() }", map[string]bool{"a": true}},
		{"bypass", "package p\nfunc a(red R){ stageFile() }", map[string]bool{"a": false}},
		{"other receiver", "package p\nfunc a(x R){ x.Text(); stageFile() }", map[string]bool{"a": false}},
		{"no staging", "package p\nfunc a(){ }", map[string]bool{}},
	}
	for _, c := range cases {
		got := stageCallers(t, "x.go", c.src)
		if len(got) != len(c.want) || (len(got) == 1 && got["a"] != c.want["a"]) {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}

func TestJobRedactorPII(t *testing.T) {
	tok := "gh" + "s_" + strings.Repeat("aB3dE5gH", 5)
	in := "token " + tok + "\nAuthor: A <a@corp.test>\nip 10.1.2.3 bot noreply@github.com 123+ard[bot]@users.noreply.github.com\n"
	cases := []struct {
		name string
		gl   func() (redact.GitleaksOptions, bool)
	}{
		{"builtin", nil},
		{"gitleaks disabled", func() (redact.GitleaksOptions, bool) { return redact.GitleaksOptions{}, false }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			red, err := JobRedactor(func() []string { return []string{"ARD_TEST_TOKEN=" + tok} }, HostPaths{}, c.gl)(Job{})
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			src := filepath.Join(dir, "in.log")
			if err := os.WriteFile(src, []byte(in), 0o600); err != nil {
				t.Fatal(err)
			}
			lr, err := red.Log(t.Context(), src, filepath.Join(dir, "out.log"))
			if err != nil || lr.Flagged {
				t.Fatalf("Log: %v flagged=%v", err, lr.Flagged)
			}
			tr, err := red.Text(t.Context(), []byte(in))
			if err != nil || tr.Flagged {
				t.Fatalf("Text: %v flagged=%v", err, tr.Flagged)
			}
			for name, got := range map[string]string{"log": string(lr.Clean), "text": string(tr.Clean)} {
				for _, bad := range []string{"a@corp.test", "10.1.2.3"} {
					if strings.Contains(got, bad) {
						t.Errorf("%s keeps %q:\n%s", name, bad, got)
					}
				}
				for _, ok := range []string{"<email>", "<ip>", "noreply@github.com", "123+ard[bot]@users.noreply.github.com"} {
					if !strings.Contains(got, ok) {
						t.Errorf("%s lost %q:\n%s", name, ok, got)
					}
				}
			}
		})
	}
}
