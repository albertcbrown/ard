package closeout

import (
	"reflect"
	"strings"
	"testing"
)

func TestWritableFor(t *testing.T) {
	tests := []struct {
		name              string
		stage, role, sect string
		wantSections      []string
		wantPrefixes      []string
		wantRoleFile      string
	}{
		{"lead: Tests only", StageTriage, "lead", "", []string{"Tests"}, nil, ".ard/7/triage-lead.md"},
		{"engineer: own section and Tests", StageTriage, "engineer", "Implementation", []string{"Implementation", "Tests"}, nil, ".ard/7/triage-engineer.md"},
		{"product-manager", StageTriage, "product-manager", "Requirements", []string{"Requirements"}, nil, ".ard/7/triage-product-manager.md"},
		{"designer: section and design/", StageTriage, "designer", "UX", []string{"UX"}, []string{".ard/7/design/"}, ".ard/7/triage-designer.md"},
		{"custom role with a section", StageTriage, "security-champion", "Security", []string{"Security"}, nil, ".ard/7/triage-security-champion.md"},
		{"custom role without one", StageTriage, "security-champion", "", nil, nil, ".ard/7/triage-security-champion.md"},
		{"worker never gets a section", StageWorker, "engineer", "Implementation", nil, nil, ".ard/7/worker-engineer.md"},
		{"reviewer", StageReview, "eng-review", "", nil, nil, ".ard/7/review-eng-review.md"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := WritableFor(7, tc.stage, tc.role, tc.sect)
			if w.RoleFile != tc.wantRoleFile || !reflect.DeepEqual(w.Sections, tc.wantSections) || !reflect.DeepEqual(w.Prefixes, tc.wantPrefixes) {
				t.Errorf("WritableFor = %+v", w)
			}
		})
	}
}

func TestCheckPlan(t *testing.T) {
	const (
		base    = "# Plan for #7\n\n## Requirements\n\nreq\n\n## Design\n\ndesign\n"
		ownImpl = "## Implementation\n\nsteps\n"
	)
	impl := []string{"Implementation"}
	both := []string{"Implementation", "Tests"}
	lead := []string{"Tests"}
	const tests1 = "## Tests\n\n- a thing\n"
	tests := []struct {
		name   string
		base   string // "" with noBase false means absent
		noBase bool
		cur    string
		own    []string
		want   string // "" = allowed, else substring of the reason
	}{
		{name: "new file, own section only", noBase: true, cur: ownImpl, own: impl},
		{name: "new file with a title", noBase: true, cur: "# Plan for #7\n\n" + ownImpl, own: impl},
		{name: "new file with another section", noBase: true, cur: "## Design\nx\n", own: impl, want: "adds section ## Design"},
		{name: "append own section", base: base, cur: base + "\n" + ownImpl, own: impl},
		{name: "replace own section in place", base: base + "\n## Implementation\n\nold\n", cur: base + "\n" + ownImpl, own: impl},
		{name: "own section moved", base: base + "\n" + ownImpl, cur: "# Plan for #7\n\n" + ownImpl + "\n## Requirements\n\nreq\n\n## Design\n\ndesign\n", own: impl},
		{name: "own section removed", base: base + "\n" + ownImpl, cur: base, own: impl},
		{name: "other section edited", base: base, cur: strings.Replace(base, "design\n", "mine\n", 1) + ownImpl, own: impl, want: "changes section ## Design"},
		{name: "other section deleted", base: base, cur: "# Plan for #7\n\n## Requirements\n\nreq\n\n" + ownImpl, own: impl, want: "removes section ## Design"},
		{name: "other section in the middle deleted", base: base + "\n## Docs\n\nd\n", cur: strings.Replace(base+"\n## Docs\n\nd\n", "## Design\n\ndesign\n\n", "", 1), own: impl, want: "removes section ## Design"},
		{name: "sections swapped", base: base, cur: "# Plan for #7\n\n## Design\n\ndesign\n\n## Requirements\n\nreq\n", own: impl, want: "changes section"},
		{name: "preamble edited", base: base, cur: strings.Replace(base, "# Plan for #7", "# Mine", 1), own: impl, want: "changed text before the first section"},
		{name: "own heading twice", base: base, cur: base + ownImpl + ownImpl, own: impl, want: "appears twice"},
		{name: "fenced ## inside own section", base: base, cur: base + "\n## Implementation\n\n```\n## Design\nx\n```\n", own: impl},
		{name: "tilde fence", base: base, cur: base + "\n## Implementation\n\n~~~\n## Design\n~~~\n", own: impl},
		{name: "unclosed fence swallows Design", base: base, cur: "# Plan for #7\n\n## Requirements\n\nreq\n\n## Implementation\n\n```\n\n## Design\n\ndesign\n", own: impl, want: "removes section ## Design"},
		{name: "closing hashes", base: "## Design ##\n\nd\n", cur: "## Design ##\n\nd\n\n" + ownImpl, own: impl},
		{name: "wrong case is a new section", base: base, cur: base + "\n## implementation\n\nx\n", own: impl, want: "adds section ## implementation"},
		{name: "crlf base unchanged", base: strings.ReplaceAll(base, "\n", "\r\n"), cur: strings.ReplaceAll(base, "\n", "\r\n") + "\r\n" + ownImpl, own: impl},
		{name: "indented heading", base: base, cur: base + "\n## Implementation\n\nx\n ## Design\nevil\n", own: impl, want: "section ## Design"},
		{name: "tab after ##", base: base, cur: base + "\n## Implementation\n\nx\n##\tDesign\nevil\n", own: impl, want: "section ## Design"},
		{name: "setext heading", base: base, cur: base + "\n## Implementation\n\nDesign\n------\nevil\n", own: impl, want: "heading-like line in own section"},
		{name: "rule after the section heading", base: base, cur: base + "\n## Implementation\n---\nx\n", own: impl},
		{name: "rule after a list item", base: base, cur: base + "\n## Implementation\n\n- item\n---\n", own: impl},
		{name: "setext in a new file's preamble", noBase: true, cur: "Title\n=====\n\n" + ownImpl, own: impl, want: "heading-like line in own section"},
		{name: "lone CR", base: base, cur: base + "\n## Implementation\n\nx\r## Design\nevil\n", own: impl, want: "section ## Design"},
		{name: "invalid backtick fence", base: base, cur: base + "\n## Implementation\n\n```a`b\n## Design\nevil\n```\n", own: impl, want: "section ## Design"},
		{name: "heading hidden in a longer fence is not a close", base: base, cur: "# Plan for #7\n\n## Requirements\n\nreq\n\n## Implementation\n\n````\n```\n## Design\n````\n", own: impl, want: "removes section ## Design"},
		{name: "lead adds Tests", base: base, cur: base + "\n" + tests1, own: lead},
		{name: "lead may not add Implementation", base: base, cur: base + "\n" + ownImpl, own: lead, want: "adds section ## Implementation"},
		{name: "lead may not edit Implementation", base: base + "\n" + ownImpl, cur: base + "\n## Implementation\n\nmine\n", own: lead, want: "changes section ## Implementation"},
		{name: "engineer edits both", base: base + "\n" + ownImpl + "\n" + tests1, cur: base + "\n## Implementation\n\nnew\n\n## Tests\n\n- b\n", own: both},
		{name: "Tests twice", base: base, cur: base + tests1 + tests1, own: both, want: "section ## Tests appears twice"},
		{name: "setext in Tests", base: base, cur: base + "\n## Tests\n\nabc\n---\n", own: both, want: "heading-like line in own section"},
		{name: "other role edits Tests", base: base + "\n" + tests1, cur: base + "\n## Tests\n\nx\n", own: impl, want: "changes section ## Tests"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := checkPlan([]byte(tc.base), !tc.noBase, []byte(tc.cur), tc.own)
			if tc.want == "" && got != "" || !strings.Contains(got, tc.want) {
				t.Errorf("checkPlan = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPlanSectionLines(t *testing.T) {
	tests := []struct {
		name    string
		plan    []byte
		heading string
		want    []int
	}{
		{"first section", []byte("# Plan\n\n## Implementation\nx\n"), "Implementation", []int{3}},
		{"later section after others", []byte("## A\na\nb\n## B\nc\n"), "B", []int{4}},
		{"duplicate headings", []byte("## A\n## B\n## A\n"), "A", []int{1, 3}},
		{"no match", []byte("## A\n"), "Z", nil},
		{"empty plan", nil, "A", nil},
		{"heading inside fence ignored", []byte("## A\n```\n## B\n```\n"), "B", nil},
		{"CRLF line endings", []byte("## A\r\nx\r\n## B\r\n"), "B", []int{3}},
		{"no trailing newline", []byte("## A\nx\n## B"), "B", []int{3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PlanSectionLines(tt.plan, tt.heading)
			if len(got) != len(tt.want) || (len(got) > 0 && !reflect.DeepEqual(got, tt.want)) {
				t.Errorf("PlanSectionLines = %v, want %v", got, tt.want)
			}
			if _, count := PlanSection(tt.plan, tt.heading); count != len(got) {
				t.Errorf("PlanSection count = %d, PlanSectionLines len = %d", count, len(got))
			}
		})
	}
}
