package ui

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/keymap"
)

// literalAllow lists the key literals a handler may switch on. Everything
// else must go through the key map (m.act), so a remapped key works and help
// shows it. Key is "function:literal"; the value says why it is fixed.
var literalAllow = map[string]string{
	"key:enter":              "log filter input mode: enter keeps the pattern",
	"key:esc":                "log filter input mode: esc cancels typing",
	"key:tab":                "log filter input mode: tab switches filter and search",
	"key:backspace":          "log filter input mode: backspace edits the typed text",
	"issueListKey:enter":     "search input mode: enter accepts the query",
	"issueListKey:esc":       "search input mode: esc cancels, and the filter bar closes on esc",
	"issueListKey:backspace": "search input mode: backspace edits the typed text",
	"issueListKey:j":         "filter bar is an input mode with fixed navigation keys",
	"issueListKey:k":         "filter bar is an input mode with fixed navigation keys",
	"issueListKey:up":        "filter bar is an input mode with fixed navigation keys",
	"issueListKey:down":      "filter bar is an input mode with fixed navigation keys",
	"issueListKey:space":     "filter bar is an input mode with fixed toggle keys",
	"issueListKey: ":         "filter bar is an input mode with fixed toggle keys",
	"issueListKey:x":         "filter bar is an input mode with fixed toggle keys",
	"issueListKey:c":         "filter bar is an input mode: clear the filters",
	"issueListKey:l":         "filter bar is an input mode: l closes it",
	"issueListKey:q":         "filter bar is an input mode: q closes it",
	"starterDialogKey:n":     "the No answer of the y/N confirm dialog",
	"handleKey:ctrl+c":       "fixed key: ctrl+c cannot be unbound, so it always force-quits",
	"operatorKey:esc":        "operator input mode: fixed editing key",
	"operatorKey:backspace":  "operator input mode: fixed editing key",
	"operatorKey:delete":     "operator input mode: fixed editing key",
	"operatorKey:left":       "operator input mode: fixed editing key",
	"operatorKey:right":      "operator input mode: fixed editing key",
	"operatorKey:home":       "operator input mode: fixed editing key",
	"operatorKey:end":        "operator input mode: fixed editing key",
	"operatorKey:ctrl+u":     "operator input mode: fixed editing key",
	"operatorKey:space":      "operator input mode: fixed editing key",
	"helpKey:pgdown":         "display name of a key in help, not a handler",
	"helpKey:space":          "display name of a key in help, not a handler",
}

// isKeyTag reports whether a switch tag or comparison operand reads the key
// pressed: a variable named key or k, or any x.String() call.
func isKeyTag(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name == "key" || x.Name == "k"
	case *ast.CallExpr:
		sel, ok := x.Fun.(*ast.SelectorExpr)
		return ok && sel.Sel.Name == "String" && len(x.Args) == 0
	}
	return false
}

// keyLiteral returns the string of a basic literal that is a key name.
func keyLiteral(e ast.Expr) (string, bool) {
	bl, ok := e.(*ast.BasicLit)
	if !ok || bl.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(bl.Value)
	if err != nil {
		return "", false
	}
	if _, err := keymap.NormalizeKey(s); err != nil {
		return "", false
	}
	return s, true
}

// keyLiteralHits parses one source file and returns "file:line: ..." for
// each key literal a key switch or comparison uses outside the allowlist.
func keyLiteralHits(fset *token.FileSet, f *ast.File) []string {
	var hits []string
	report := func(fn string, pos token.Pos, lit string) {
		if _, ok := literalAllow[fn+":"+lit]; ok {
			return
		}
		hits = append(hits, fmt.Sprintf("%s: %s uses key literal %q: resolve an action with m.act instead, or allowlist it with a reason", fset.Position(pos), fn, lit))
	}
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Body == nil {
			continue
		}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.SwitchStmt:
				if x.Tag == nil || !isKeyTag(x.Tag) {
					return true
				}
				for _, c := range x.Body.List {
					for _, e := range c.(*ast.CaseClause).List {
						if lit, ok := keyLiteral(e); ok {
							report(fd.Name.Name, e.Pos(), lit)
						}
					}
				}
			case *ast.BinaryExpr:
				if x.Op != token.EQL && x.Op != token.NEQ {
					return true
				}
				if lit, ok := keyLiteral(x.Y); ok && isKeyTag(x.X) {
					report(fd.Name.Name, x.Y.Pos(), lit)
				}
			}
			return true
		})
	}
	return hits
}

func TestNoKeyLiteralsInHandlers(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var hits []string
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, name, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		hits = append(hits, keyLiteralHits(fset, f)...)
	}
	sort.Strings(hits)
	for _, h := range hits {
		t.Error(h)
	}
}

func hitsIn(t *testing.T, src string) []string {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	return keyLiteralHits(fset, f)
}

func TestKeyLiteralCheckerSelfTest(t *testing.T) {
	planted := `package ui
func (m Model) handle(k tea.KeyPressMsg) {
	switch k.String() {
	case "h":
	}
}`
	if got := hitsIn(t, planted); len(got) != 1 {
		t.Errorf("planted literal: hits = %v, want 1", got)
	}
	cmp := `package ui
func handle(key string) { if key == "enter" {} }`
	if got := hitsIn(t, cmp); len(got) != 1 {
		t.Errorf("planted comparison: hits = %v, want 1", got)
	}
	clean := `package ui
func (m Model) handle(k tea.KeyPressMsg) {
	switch m.act(s, k.String()) {
	case "open", "help":
	}
	switch label {
	case "left":
	}
}`
	if got := hitsIn(t, clean); len(got) != 0 {
		t.Errorf("action-only source: hits = %v, want none", got)
	}
}

// dashBoxHintHits returns a hit for each string literal passed as the title
// or right-hand hint of a dashBox call that starts with a key name and a
// colon, such as "l: full log": a hint must come from the effective key.
func dashBoxHintHits(fset *token.FileSet, f *ast.File) []string {
	var hits []string
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if id, ok := call.Fun.(*ast.Ident); !ok || id.Name != "dashBox" || len(call.Args) < 3 {
			return true
		}
		for _, a := range call.Args[1:3] {
			ast.Inspect(a, func(n ast.Node) bool {
				bl, ok := n.(*ast.BasicLit)
				if !ok || bl.Kind != token.STRING {
					return true
				}
				s, err := strconv.Unquote(bl.Value)
				if err != nil {
					return true
				}
				if i := strings.Index(s, ": "); i > 0 {
					if _, err := keymap.NormalizeKey(s[:i]); err == nil {
						hits = append(hits, fmt.Sprintf("%s: dashBox text %q starts with a key literal: build it from m.keyLabel", fset.Position(bl.Pos()), s))
					}
				}
				return true
			})
		}
		return true
	})
	return hits
}

func TestNoKeyLiteralsInBoxTitles(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, name, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, h := range dashBoxHintHits(fset, f) {
			t.Error(h)
		}
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x.go", `package ui
func f() { dashBox(g, "Recent events", "l: full log", nil, 1, 1, false) }`, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := dashBoxHintHits(fset, f); len(got) != 1 {
		t.Errorf("planted hint: hits = %v, want 1", got)
	}
}
