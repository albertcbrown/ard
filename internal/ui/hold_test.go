package ui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/snapshot"
)

type holdCall struct {
	n       int
	release bool
}

func holdModel(view int, calls *[]holdCall, labels []string) Model {
	s := fixed()
	s.Open = []snapshot.OpenIssue{{Number: 7, Title: "Held \x1b[31mthing\x1b[0m", Labels: labels}}
	s.Issues = []snapshot.IssueView{{Issue: 7, State: "blocked"}}
	s.Queue = nil
	m := model(80, 24, s).WithHold(func(n int, release bool) (string, error) {
		*calls = append(*calls, holdCall{n, release})
		return fmt.Sprintf("done #%d", n), nil
	})
	m.view = view
	m.selected = 0
	return m
}

func TestHoldKeyPrompts(t *testing.T) {
	for _, tc := range []struct {
		name    string
		view    int
		labels  []string
		key     string
		prompt  string
		opens   bool
		release bool
	}{
		{"release in view 3", 3, []string{"ard:needs-human"}, "h", "Release #7 (remove ard:needs-human from the issue and its PR)? [y/N]", true, true},
		{"hold in view 3", 3, nil, "h", "Hold #7 (add ard:needs-human)? [y/N]", true, false},
		{"hold in view 1", 1, []string{"ard:approved"}, "h", "Hold #7", true, false},
		{"H elsewhere inert", 3, nil, "H", "", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls []holdCall
			m := holdModel(tc.view, &calls, tc.labels)
			m, _ = press(m, tc.key)
			if (m.confirmHold != nil) != tc.opens {
				t.Fatalf("prompt open = %v", m.confirmHold != nil)
			}
			if !tc.opens {
				return
			}
			if m.confirmHold.Release != tc.release || m.confirmHold.Issue != 7 {
				t.Fatalf("prompt %+v", m.confirmHold)
			}
			if out := ansi.Strip(Render(m)); !strings.Contains(out, tc.prompt) {
				t.Fatalf("no %q in:\n%s", tc.prompt, out)
			}
		})
	}
}

func TestHoldKeyConfirm(t *testing.T) {
	for _, tc := range []struct {
		key  string
		runs bool
	}{{"y", true}, {"n", false}, {"esc", false}, {"enter", false}, {"x", false}} {
		t.Run(tc.key, func(t *testing.T) {
			var calls []holdCall
			m, _ := press(holdModel(3, &calls, []string{"ard:needs-human"}), "h")
			m, cmd := press(m, tc.key)
			if m.confirmHold != nil {
				t.Fatal("prompt not cleared")
			}
			if tc.runs {
				if cmd == nil {
					t.Fatal("no command")
				}
				msg := cmd()
				n, _ := m.Update(msg)
				m = n.(Model)
				if len(calls) != 1 || calls[0] != (holdCall{7, true}) {
					t.Fatalf("calls %v", calls)
				}
				if m.toast != "done #7" {
					t.Fatalf("toast %q", m.toast)
				}
			} else if len(calls) != 0 || cmd != nil {
				t.Fatalf("ran: %v", calls)
			}
		})
	}
}

func TestHoldKeyError(t *testing.T) {
	s := fixed()
	s.Open = []snapshot.OpenIssue{{Number: 7, Title: "t"}}
	s.Issues = []snapshot.IssueView{{Issue: 7}}
	m := model(80, 24, s).WithHold(func(int, bool) (string, error) { return "", errors.New("bad\x1b[31m") })
	m.view, m.selected = 3, 0
	m, _ = press(m, "h")
	m, cmd := press(m, "y")
	n, _ := m.Update(cmd())
	m = n.(Model)
	if m.toast != "hold #7 failed: bad" {
		t.Fatalf("toast %q", m.toast)
	}
}

func TestHoldKeyInertWithoutFunc(t *testing.T) {
	var calls []holdCall
	m := holdModel(3, &calls, nil)
	m.hold = nil
	m, _ = press(m, "h")
	if m.confirmHold != nil {
		t.Fatal("prompt opened")
	}
}

func TestHoldKeyDetail(t *testing.T) {
	var calls []holdCall
	m := holdModel(3, &calls, []string{"ard:needs-human"})
	m, _ = press(m, "enter")
	if !m.detail {
		t.Fatal("detail not open")
	}
	m, _ = press(m, "h")
	if m.confirmHold == nil || !m.confirmHold.Release || m.confirmHold.Issue != 7 {
		t.Fatalf("prompt %+v", m.confirmHold)
	}
	if f := m.footer(); !strings.Contains(f, "any other key cancels") {
		t.Fatalf("footer %q", f)
	}
	nm, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	out := Render(nm.(Model))
	if !strings.Contains(out, "Release #7 (remove ard:needs-human from the issue and its PR)? [y/N]") {
		t.Fatalf("drill-in prompt not drawn:\n%s", out)
	}
}

func TestHoldKeyFor(t *testing.T) {
	if holdKeyFor(2) != "H" || holdKeyFor(3) != "h" {
		t.Fatal("wrong keys")
	}
	var calls []holdCall
	m := holdModel(2, &calls, nil)
	if f := m.footer(); !strings.Contains(f, "H hold/release") || !strings.Contains(f, "h/l stage") {
		t.Fatalf("view 2 footer %q", f)
	}
}

func TestHoldGolden(t *testing.T) {
	for name, labels := range map[string][]string{"hold-release": {"ard:needs-human"}, "hold-add": nil} {
		t.Run(name, func(t *testing.T) {
			var calls []holdCall
			m, _ := press(holdModel(3, &calls, labels), "h")
			for _, sz := range [][2]int{{80, 24}, {18, 8}} {
				m.width, m.height = sz[0], sz[1]
				out := Render(m)
				checkFrame(t, out, sz[0], sz[1])
				if sz[0] != 80 {
					continue
				}
				got := ansi.Strip(out) + "\n"
				p := filepath.Join("testdata", name+".golden")
				if *update {
					if err := os.WriteFile(p, []byte(got), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				want, err := os.ReadFile(p)
				if err != nil {
					t.Fatal(err)
				}
				if got != string(want) {
					t.Fatalf("golden mismatch:\n%s", got)
				}
			}
		})
	}
}

func TestHoldKeyView2(t *testing.T) {
	var calls []holdCall
	m := holdModel(2, &calls, []string{"ard:needs-human"})
	m.snap.Queue = []snapshot.QueueItem{{Issue: 7, Title: "t", Role: "engineer"}}
	for i, c := range buildStages(m.snap) {
		for j, cd := range c.Cards {
			if cd.Issue == 7 {
				m.stage, m.card = i, j
			}
		}
	}
	if m.cardIssue() != 7 {
		t.Fatalf("card issue %d", m.cardIssue())
	}
	h, _ := press(m, "h")
	if h.confirmHold != nil {
		t.Fatal("h opened the prompt in view 2")
	}
	H, _ := press(m, "H")
	if H.confirmHold == nil || !H.confirmHold.Release || H.confirmHold.Issue != 7 {
		t.Fatalf("prompt %+v", H.confirmHold)
	}
}
