package closeout

import "testing"

func TestMergeOwnSectionsTests(t *testing.T) {
	own := []string{"Implementation", "Tests"}
	got, err := mergeOwnSections(own)([]byte("## Requirements\nr2\n## Tests\nold\n"), true,
		[]byte("## Requirements\nr1\n## Implementation\nimpl\n## Tests\nnew\n"))
	want := "## Requirements\nr2\n## Tests\nnew\n## Implementation\nimpl\n"
	if err != nil || string(got) != want {
		t.Fatalf("got %q, %v, want %q", got, err, want)
	}
	if _, err := mergeOwnSections(own)([]byte("## Tests\nx\n## Tests\ny\n"), true, []byte("## Tests\nn\n")); err == nil {
		t.Error("duplicate Tests on main must fail closed")
	}
}

func TestMergeOwnSections(t *testing.T) {
	own := []string{"Implementation"}
	tests := []struct {
		name, cur, mine, want string
		exists, err           bool
	}{
		{"other_section_changed_on_main", "## Requirements\nv2\n", "## Requirements\nv1\n## Implementation\nnew\n",
			"## Requirements\nv2\n## Implementation\nnew\n", true, false},
		{"own_replaced_in_place", "## Implementation\nold\n## Risk\nr\n", "## Implementation\nnew\n",
			"## Implementation\nnew\n## Risk\nr\n", true, false},
		{"own_removed_by_job", "## A\na\n## Implementation\nold\n", "## A\na\n", "## A\na\n", true, false},
		{"cur_missing", "", "## Implementation\nnew\n", "## Implementation\nnew\n", false, false},
		{"cur_unchanged", "## A\na\n## Implementation\nold\n", "## A\na\n## Implementation\nnew\n",
			"## A\na\n## Implementation\nnew\n", true, false},
		{"fenced_heading", "## A\n```\n## Implementation\n```\n", "## Implementation\nnew\n",
			"## A\n```\n## Implementation\n```\n## Implementation\nnew\n", true, false},
		{"missing_newline", "## A\na", "## Implementation\nnew\n", "## A\na\n## Implementation\nnew\n", true, false},
		{"duplicate_own_in_cur", "## Implementation\nx\n## Implementation\ny\n", "## Implementation\nnew\n", "", true, true},
		{"unlisted_owned_section_keeps_main", "## Implementation\nold\n## Tests\nmain\n", "## Implementation\nnew\n## Tests\nstale\n",
			"## Implementation\nnew\n## Tests\nmain\n", true, false},
		{"unlisted_owned_section_not_added", "## Implementation\nold\n", "## Implementation\nnew\n## Tests\nstale\n",
			"## Implementation\nnew\n", true, false},
		{"duplicate_other_owned_on_main_is_fine_when_unlisted", "## Tests\nx\n## Tests\ny\n", "## Implementation\nnew\n",
			"## Tests\nx\n## Tests\ny\n## Implementation\nnew\n", true, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := mergeOwnSections(own)([]byte(tc.cur), tc.exists, []byte(tc.mine))
			if (err != nil) != tc.err {
				t.Fatalf("err = %v, want error %v", err, tc.err)
			}
			if err == nil && string(got) != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
