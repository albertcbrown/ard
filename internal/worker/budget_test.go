package worker

import (
	"fmt"
	"strings"
	"testing"
)

func TestBudget(t *testing.T) {
	tests := []struct {
		name     string
		size     string
		cap      int
		override map[string]int
		want     int
	}{
		{"S", "S", 3000, nil, 200},
		{"M", "M", 3000, nil, 800},
		{"L cap 3000", "L", 3000, nil, 3000},
		{"L cap 1000", "L", 1000, nil, 1000},
		{"override S", "S", 3000, map[string]int{"S": 100}, 100},
		{"override S leaves M", "M", 3000, map[string]int{"S": 100}, 800},
		{"override L", "L", 3000, map[string]int{"L": 1500}, 1500},
		{"missing size", "", 2500, nil, 2500},
		{"unknown size", "huge", 2500, nil, 2500},
		{"XL", "XL", 2500, nil, 2500},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Budget(tt.size, tt.cap, tt.override); got != tt.want {
				t.Fatalf("Budget = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestCheckScopeLines(t *testing.T) {
	tests := []struct {
		name       string
		size       string
		lines      int
		over, hold bool
	}{
		{"within", "S", 150, false, false},
		{"at budget", "S", 200, false, false},
		{"over", "S", 300, true, false},
		{"far over", "S", 640, true, true},
		{"exactly 2x", "S", 400, true, false},
		{"2x plus one", "S", 401, true, true},
		{"missing size", "", 2900, false, false},
		{"above role cap", "S", 3001, true, false},
		{"L never held under cap", "L", 3000, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := CheckScope(tt.size, nil, nil, tt.lines, 3000, nil)
			if s.Over != tt.over || s.Hold != tt.hold {
				t.Fatalf("Over=%v Hold=%v, want %v %v", s.Over, s.Hold, tt.over, tt.hold)
			}
		})
	}
	s := CheckScope("S", nil, nil, 640, 3000, nil)
	if want := "larger than planned (S, 640 lines, budget 200)"; s.Note() != want {
		t.Fatalf("Note = %q, want %q", s.Note(), want)
	}
	if n := CheckScope("S", nil, nil, 10, 3000, nil).Note(); n != "" {
		t.Fatalf("Note within budget = %q", n)
	}
}

func TestCheckScopeOutside(t *testing.T) {
	ch := func(paths ...string) []Change {
		var out []Change
		for _, p := range paths {
			out = append(out, Change{Path: p})
		}
		return out
	}
	globs := []string{"internal/worker/**"}
	got := CheckScope("M", globs, ch("internal/worker/a.go", "internal/ui/x.go", "internal/ui/x_test.go", "docs/a.md", "internal/ui/testdata/f", "README.md"), 10, 3000, nil)
	if len(got.Outside) != 1 || got.Outside[0] != "internal/ui/x.go" {
		t.Fatalf("Outside = %v", got.Outside)
	}
	if got := CheckScope("M", nil, ch("a/b.go"), 10, 3000, nil); len(got.Outside) != 0 {
		t.Fatalf("no globs: Outside = %v", got.Outside)
	}
	var many []string
	for i := 0; i < 25; i++ {
		many = append(many, fmt.Sprintf("other/f%02d.go", i))
	}
	got = CheckScope("M", globs, ch(many...), 10, 3000, nil)
	if len(got.Outside) != maxOutside+1 || !strings.HasPrefix(got.Outside[maxOutside], "and 5 more") {
		t.Fatalf("Outside = %v", got.Outside)
	}
	if !CheckScope("M", globs, ch("x.go"), 10, 3000, nil).Empty() == false {
		t.Fatal("Empty should be false with outside files")
	}
}
