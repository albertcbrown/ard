package github

import (
	"reflect"
	"testing"

	gogh "github.com/google/go-github/v88/github"
)

func TestStr(t *testing.T) {
	empty, x := "", "x"
	tests := []struct {
		name string
		in   *string
		want string
	}{
		{"nil", nil, ""},
		{"empty", &empty, ""},
		{"value", &x, "x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := str(tt.in); got != tt.want {
				t.Fatalf("str = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestIssueAssignees(t *testing.T) {
	a, b, empty := "alice", "bob", ""
	tests := []struct {
		name string
		in   []*gogh.User
		want []string
	}{
		{"none", nil, nil},
		{"two", []*gogh.User{{Login: &a}, {Login: &b}}, []string{"alice", "bob"}},
		{"nil and empty skipped", []*gogh.User{nil, {Login: &empty}, {Login: &b}}, []string{"bob"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := issueFrom(&gogh.Issue{Assignees: tt.in}).Assignees
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("assignees = %v, want %v", got, tt.want)
			}
		})
	}
}
