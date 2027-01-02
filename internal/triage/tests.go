package triage

import (
	"fmt"
	"path"
	"strings"

	"github.com/albertcbrown/ard/internal/closeout"
	"github.com/albertcbrown/ard/internal/config"
)

const (
	maxTestCases    = 50
	maxTestsLineLen = 500
)

// TestCase is one behaviour of the plan's "## Tests" section. Line is its
// line in the section text (the heading is line 1). A draft case from the
// lead has only Behaviour.
type TestCase struct {
	Line                     int
	Behaviour                string
	File, Package, Name      string
	hasFile, hasPkg, hasName bool
}

// TestsError names the first problem in a Tests section. Its text is fixed
// and carries the line number only, never text from the plan.
type TestsError struct {
	Line int
	Msg  string
}

// Error returns the fixed message "tests section: <Msg> (line <Line>)". It
// carries the line number only, never text from the plan.
func (e *TestsError) Error() string {
	return fmt.Sprintf("tests section: %s (line %d)", e.Msg, e.Line)
}

func tErr(line int, msg string) error { return &TestsError{Line: line, Msg: msg} }

// ParseTests parses the text of a "## Tests" section (the heading line
// first). Besides the heading, only blank lines, "- " case lines and
// two-space-indented "- key: value" lines are allowed. A case has all of
// file, package and name, or none of them (the lead's draft); Complete
// rejects the draft.
func ParseTests(section string) ([]TestCase, error) {
	var cases []TestCase
	var cur *TestCase
	for i, raw := range strings.Split(section, "\n") {
		line := i + 1
		raw = strings.TrimSuffix(raw, "\r")
		if len(raw) > maxTestsLineLen {
			return nil, tErr(line, "line too long")
		}
		if i == 0 {
			continue // the heading
		}
		switch {
		case strings.TrimSpace(raw) == "":
		case strings.HasPrefix(raw, "  - "):
			if cur == nil {
				return nil, tErr(line, "key line before a case")
			}
			k, v, ok := strings.Cut(raw[4:], ":")
			v = strings.TrimSpace(v)
			if !ok || v == "" {
				return nil, tErr(line, "malformed key line")
			}
			if len(v) >= 2 && v[0] == '`' && v[len(v)-1] == '`' {
				v = v[1 : len(v)-1]
			}
			var dup bool
			switch k {
			case "file":
				dup, cur.File, cur.hasFile = cur.hasFile, v, true
			case "package":
				dup, cur.Package, cur.hasPkg = cur.hasPkg, v, true
			case "name":
				dup, cur.Name, cur.hasName = cur.hasName, v, true
			default:
				return nil, tErr(line, "unknown key")
			}
			if dup {
				return nil, tErr(line, "duplicate key")
			}
		case strings.HasPrefix(raw, "- "):
			if len(cases) == maxTestCases {
				return nil, tErr(line, "too many cases")
			}
			b := strings.TrimSpace(raw[2:])
			if b == "" {
				return nil, tErr(line, "empty case")
			}
			cases = append(cases, TestCase{Line: line, Behaviour: b})
			cur = &cases[len(cases)-1]
		default:
			return nil, tErr(line, "unexpected line")
		}
	}
	if len(cases) == 0 {
		return nil, tErr(1, "no cases")
	}
	seen := map[[2]string]bool{}
	for _, c := range cases {
		n := 0
		for _, h := range []bool{c.hasFile, c.hasPkg, c.hasName} {
			if h {
				n++
			}
		}
		if n == 0 {
			continue
		}
		if n != 3 {
			return nil, tErr(c.Line, "case needs file, package and name together")
		}
		if msg := checkTestFile(c.File); msg != "" {
			return nil, tErr(c.Line, msg)
		}
		want := "."
		if d := path.Dir(c.File); d != "." {
			want = "./" + d
		}
		if c.Package != want {
			return nil, tErr(c.Line, "package does not match the directory of file")
		}
		if !validTestName(c.Name) {
			return nil, tErr(c.Line, "invalid test name")
		}
		k := [2]string{c.Package, c.Name}
		if seen[k] {
			return nil, tErr(c.Line, "duplicate package and name")
		}
		seen[k] = true
	}
	return cases, nil
}

func checkTestFile(f string) string {
	if cleanInputPath(f) != nil {
		return "invalid file path"
	}
	if !strings.HasSuffix(f, "_test.go") || strings.HasSuffix(f, "/_test.go") || f == "_test.go" {
		return "file must end in _test.go"
	}
	return ""
}

// validTestName accepts an ASCII identifier that starts with Test or Fuzz and
// has no lower-case letter right after the prefix (go test's own rule).
func validTestName(n string) bool {
	if !strings.HasPrefix(n, "Test") && !strings.HasPrefix(n, "Fuzz") {
		return false
	}
	rest := n[4:]
	if rest == "" || rest[0] >= 'a' && rest[0] <= 'z' {
		return false
	}
	for _, r := range rest {
		ok := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_'
		if !ok {
			return false
		}
	}
	return true
}

// Complete reports the first case without file, package and name.
func Complete(cs []TestCase) error {
	for _, c := range cs {
		if !c.hasFile || !c.hasPkg || !c.hasName {
			return tErr(c.Line, "case has no file, package and name")
		}
	}
	return nil
}

// CheckPlanTests checks the "## Tests" section of plan.md. No section is
// (false, nil). Line numbers in the error are lines of plan.
func CheckPlanTests(plan []byte) (present bool, err error) {
	text, n := closeout.PlanSection(plan, config.TestsSection)
	if n == 0 {
		return false, nil
	}
	starts := closeout.PlanSectionLines(plan, config.TestsSection)
	if n > 1 {
		return true, tErr(starts[1], "section appears more than once")
	}
	off := starts[0] - 1
	shift := func(err error) error {
		if te, ok := err.(*TestsError); ok {
			return &TestsError{Line: te.Line + off, Msg: te.Msg}
		}
		return err
	}
	cs, err := ParseTests(text)
	if err != nil {
		return true, shift(err)
	}
	return true, shift(Complete(cs))
}
