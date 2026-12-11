package labels

import "testing"

func TestHasArd(t *testing.T) {
	for _, c := range []struct {
		ls   []string
		want bool
	}{
		{nil, false}, {[]string{"bug"}, false}, {[]string{"hard:x"}, false},
		{[]string{"bug", "ard:x"}, true}, {[]string{"ARD:x"}, true},
	} {
		if got := HasArd(c.ls); got != c.want {
			t.Errorf("HasArd(%v) = %v", c.ls, got)
		}
	}
}

func TestWorkable(t *testing.T) {
	req := "ard:worker:engineer"
	for _, c := range []struct {
		name    string
		ls      []string
		approve bool
		running bool
		want    bool
	}{
		{"pending", []string{"ard:pending"}, false, false, true},
		{"worker request", []string{req}, false, false, true},
		{"running label", []string{req, req + ":running"}, false, false, false},
		{"done label", []string{req, req + ":done"}, false, false, false},
		{"hold", []string{req, "ard:hold"}, false, false, false},
		{"needs-human", []string{req, "ard:needs-human"}, false, false, false},
		{"executor failed", []string{req, "ard:executor:failed"}, false, false, false},
		{"approval missing", []string{req}, true, false, false},
		{"approved", []string{req, "ard:approved"}, true, false, true},
		{"triage request needs no approval", []string{"ard:triage:engineer"}, true, false, true},
		{"no ard label", []string{"bug"}, false, false, false},
		{"other role still open", []string{req, req + ":done", "ard:worker:docs"}, false, false, true},
		{"running job", nil, false, true, true},
		{"running job on hold", []string{"ard:hold"}, false, true, false},
	} {
		if got := Workable(c.ls, c.approve, c.running); got != c.want {
			t.Errorf("%s: got %v", c.name, got)
		}
	}
}
