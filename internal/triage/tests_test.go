package triage

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

const goodCase = "- does a thing\n  - file: internal/triage/x_test.go\n  - package: ./internal/triage\n  - name: TestX\n"

func TestParseTests(t *testing.T) {
	long := "- " + strings.Repeat("a", 500) + "\n"
	var many strings.Builder
	for i := 0; i < 51; i++ {
		fmt.Fprintf(&many, "- b%d\n  - file: x_test.go\n  - package: .\n  - name: TestN%d\n", i, i)
	}
	tests := []struct {
		name     string
		body     string
		wantLine int // 0 = ok
		draft    bool
	}{
		{name: "valid", body: goodCase},
		{name: "two cases", body: goodCase + "\n" + strings.Replace(goodCase, "TestX", "TestY", 1)},
		{name: "backticks", body: "- b\n  - file: `a/b_test.go`\n  - package: `./a`\n  - name: `TestB`\n"},
		{name: "root file", body: "- b\n  - file: b_test.go\n  - package: .\n  - name: FuzzB\n"},
		{name: "draft parses", body: "- only words\n", draft: true},
		{name: "no cases", body: "\n", wantLine: 1},
		{name: "stray prose", body: goodCase + "hello\n", wantLine: 6},
		{name: "unknown key", body: "- b\n  - other: x\n", wantLine: 3},
		{name: "duplicate key", body: goodCase + "  - name: TestZ\n", wantLine: 6},
		{name: "one key", body: "- b\n  - name: TestB\n", wantLine: 2},
		{name: "two keys", body: "- b\n  - name: TestB\n  - file: b_test.go\n", wantLine: 2},
		{name: "key before case", body: "  - name: TestB\n", wantLine: 2},
		{name: "absolute file", body: strings.Replace(goodCase, "internal/triage/x_test.go", "/x_test.go", 1), wantLine: 2},
		{name: "dotdot", body: strings.Replace(goodCase, "internal/triage/x_test.go", "../x_test.go", 1), wantLine: 2},
		{name: "under .ard", body: "- b\n  - file: .ard/x_test.go\n  - package: ./.ard\n  - name: TestB\n", wantLine: 2},
		{name: "under .github", body: "- b\n  - file: .github/x_test.go\n  - package: ./.github\n  - name: TestB\n", wantLine: 2},
		{name: "not _test.go", body: strings.Replace(goodCase, "x_test.go", "x.go", 1), wantLine: 2},
		{name: "bad chars", body: strings.Replace(goodCase, "x_test.go", "x y_test.go", 1), wantLine: 2},
		{name: "package mismatch", body: strings.Replace(goodCase, "./internal/triage", "./internal/other", 1), wantLine: 2},
		{name: "root package dot-slash", body: "- b\n  - file: b_test.go\n  - package: ./\n  - name: TestB\n", wantLine: 2},
		{name: "lower after prefix", body: strings.Replace(goodCase, "TestX", "Testfoo", 1), wantLine: 2},
		{name: "underscore ok", body: strings.Replace(goodCase, "TestX", "Test_x", 1)},
		{name: "slash in name", body: strings.Replace(goodCase, "TestX", "TestA/b", 1), wantLine: 2},
		{name: "space in name", body: strings.Replace(goodCase, "TestX", "Test A", 1), wantLine: 2},
		{name: "benchmark", body: strings.Replace(goodCase, "TestX", "BenchmarkX", 1), wantLine: 2},
		{name: "prefix alone", body: strings.Replace(goodCase, "TestX", "Test", 1), wantLine: 2},
		{name: "duplicate pair", body: goodCase + goodCase, wantLine: 6},
		{name: "51 cases", body: many.String(), wantLine: 202},
		{name: "long line", body: long, wantLine: 2},
		{name: "crlf", body: strings.ReplaceAll(goodCase, "\n", "\r\n")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			secret := "SECRET-" + tc.name
			cs, err := ParseTests("## Tests\n" + tc.body)
			if tc.wantLine == 0 {
				if err != nil {
					t.Fatalf("err = %v", err)
				}
				if cerr := Complete(cs); (cerr != nil) != tc.draft {
					t.Errorf("Complete = %v, want draft %v", cerr, tc.draft)
				}
				return
			}
			var te *TestsError
			if !errors.As(err, &te) || te.Line != tc.wantLine {
				t.Fatalf("err = %v, want line %d", err, tc.wantLine)
			}
			if strings.Contains(err.Error(), "internal/") || strings.Contains(err.Error(), secret) || strings.Contains(err.Error(), "Test") {
				t.Errorf("error quotes plan text: %q", err)
			}
		})
	}
}

func TestCheckPlanTests(t *testing.T) {
	tests := []struct {
		name     string
		plan     string
		present  bool
		wantLine int
	}{
		{name: "no section", plan: "# Plan\n\n## Implementation\n\nx\n"},
		{name: "fenced is not a section", plan: "# Plan\n\n```\n## Tests\n- x\n```\n"},
		{name: "valid", plan: "# Plan\n\n## Tests\n\n" + goodCase, present: true},
		{name: "draft is incomplete", plan: "# Plan\n\n## Tests\n\n- words\n", present: true, wantLine: 5},
		{name: "invalid line is a plan line", plan: "# Plan\n\n## Impl\n\nx\n\n## Tests\n\njunk\n", present: true, wantLine: 9},
		{name: "twice", plan: "## Tests\n\n" + goodCase + "\n## Tests\n\n" + goodCase, present: true, wantLine: 8},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			present, err := CheckPlanTests([]byte(tc.plan))
			if present != tc.present {
				t.Errorf("present = %v", present)
			}
			var te *TestsError
			switch {
			case tc.wantLine == 0 && err != nil:
				t.Errorf("err = %v", err)
			case tc.wantLine != 0 && (!errors.As(err, &te) || te.Line != tc.wantLine):
				t.Errorf("err = %v, want line %d", err, tc.wantLine)
			}
		})
	}
}
