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
	label   string
	release bool
}

func holdModel(view int, calls *[]holdCall, labels []string) Model {
	s := fixed()
	s.Open = []snapshot.OpenIssue{{Number: 7, Title: "Held \x1b[31mthing\x1b[0m", Labels: labels}}
	s.Issues = []snapshot.IssueView{{Issue: 7, State: "blocked"}}
	s.Queue = nil
	m := model(80, 24, s).WithHold(func(n int, label string, release bool) (string, error) {
		*calls = append(*calls, holdCall{n, label, release})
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
		{"release in view 3", 3, []string{"ard:needs-human"}, "h", "Clear needs-human on #7 (and its open ard PR)? ard can pick it up again. [y/N]", true, true},
		{"hold in view 3", 3, nil, "h", "#7 needs a person? Adds ard:needs-human", true, false},
		{"hold in view 1", 1, []string{"ard:approved"}, "h", "#7 needs a person?", true, false},
		{"hold in view 3", 3, nil, "H", "Hold #7? Adds ard:hold", true, false},
		{"release hold in view 3", 3, []string{"ard:hold"}, "H", "Release hold on #7? [y/N]", true, true},
		{"hold with needs-human only", 3, []string{"ard:needs-human"}, "H", "Hold #7? Adds ard:hold", true, false},
		{"hold in view 1", 1, []string{"ard:approved"}, "H", "Hold #7? Adds ard:hold", true, false},
		{"hold in view 4", 4, nil, "H", "", true, false},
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
			if out := ansi.Strip(Render(m)); tc.prompt != "" && !strings.Contains(out, tc.prompt) {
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
				if len(calls) != 1 || calls[0] != (holdCall{7, "ard:needs-human", true}) {
					t.Fatalf("calls %v", calls)
				}
				if m.toast != "#7 cleared: ard can work on it again" {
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
	m := model(80, 24, s).WithHold(func(int, string, bool) (string, error) { return "", errors.New("bad\x1b[31m") })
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
	hm, _ := press(m, "H")
	if hm.confirmHold == nil || hm.confirmHold.Label != "ard:hold" || hm.confirmHold.Release {
		t.Fatalf("H prompt %+v", hm.confirmHold)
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
	if !strings.Contains(out, "Clear needs-human on #7 (and its open ard PR)? ard can pick it up again. [y/N]") {
		t.Fatalf("drill-in prompt not drawn:\n%s", out)
	}
}

func TestHoldFooterView2(t *testing.T) {
	var calls []holdCall
	m := holdModel(2, &calls, nil)
	if f := m.footer(); !strings.Contains(f, "h human  H hold") || !strings.Contains(f, "←/→ stage") || strings.Contains(f, "h/l") {
		t.Fatalf("view 2 footer %q", f)
	}
}

func TestHoldLabelCall(t *testing.T) {
	var calls []holdCall
	m, _ := press(holdModel(3, &calls, []string{"ard:hold"}), "H")
	m, cmd := press(m, "y")
	n, _ := m.Update(cmd())
	m = n.(Model)
	if len(calls) != 1 || calls[0] != (holdCall{7, "ard:hold", true}) {
		t.Fatalf("calls %v", calls)
	}
}

func TestHoldToastRunningJob(t *testing.T) {
	for _, tc := range []struct {
		stage, line, want string
	}{
		{"worker", "held #7", "held #7; the running worker job finishes first"},
		{"worker", "dry-run: would hold #7", "dry-run: would hold #7"},
		{"triage", "held #7", "held #7"},
	} {
		var calls []holdCall
		m := holdModel(3, &calls, nil)
		m.snap.Running = []snapshot.RunningJob{{Issue: 7, Stage: tc.stage}}
		n, _ := m.Update(holdDoneMsg{n: 7, label: "ard:hold", line: tc.line})
		if got := n.(Model).toast; got != tc.want {
			t.Fatalf("toast %q, want %q", got, tc.want)
		}
	}
	var calls []holdCall
	n, _ := holdModel(3, &calls, nil).Update(holdDoneMsg{n: 7, label: "ard:hold", line: "held #7"})
	if got := n.(Model).toast; got != "held #7" {
		t.Fatalf("toast %q", got)
	}
}

func TestHoldGolden(t *testing.T) {
	for name, labels := range map[string][]string{"hold-release": {"ard:needs-human"}, "hold-add": nil, "hold-label-release": {"ard:hold"}, "hold-label-add": nil} {
		t.Run(name, func(t *testing.T) {
			var calls []holdCall
			key := "h"
			if strings.HasPrefix(name, "hold-label") {
				key = "H"
			}
			m, _ := press(holdModel(3, &calls, labels), key)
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
	for i, c := range buildStages(m.snap, m.clock()) {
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
	if h.confirmHold == nil || h.confirmHold.Label != "ard:needs-human" || !h.confirmHold.Release || h.confirmHold.Issue != 7 {
		t.Fatalf("h prompt %+v", h.confirmHold)
	}
	H, _ := press(m, "H")
	if H.confirmHold == nil || H.confirmHold.Label != "ard:hold" || H.confirmHold.Release || H.confirmHold.Issue != 7 {
		t.Fatalf("H prompt %+v", H.confirmHold)
	}
	l, _ := press(m, "l")
	if l.stage != m.stage || l.confirmHold != nil {
		t.Fatal("l is not inert in view 2")
	}
}

func TestRetryKey(t *testing.T) {
	const failed = "ard:executor:failed"
	for _, view := range []int{1, 3} {
		for _, tc := range []struct {
			key  string
			runs bool
		}{{"y", true}, {"n", false}, {"esc", false}, {"x", false}} {
			t.Run(fmt.Sprintf("view%d/%s", view, tc.key), func(t *testing.T) {
				var calls []holdCall
				m := holdModel(view, &calls, []string{failed})
				m.snap.Queue = []snapshot.QueueItem{{Issue: 7, Title: "t", Role: "engineer"}}
				m, _ = press(m, "t")
				if p := m.confirmHold; p == nil || p.Label != failed || !p.Release || p.Issue != 7 {
					t.Fatalf("view %d prompt %+v", view, p)
				}
				m, cmd := press(m, tc.key)
				if tc.runs {
					n, _ := m.Update(cmd())
					m = n.(Model)
					if len(calls) != 1 || calls[0] != (holdCall{7, failed, true}) {
						t.Fatalf("calls %v", calls)
					}
				} else if len(calls) != 0 || cmd != nil {
					t.Fatalf("ran: %v", calls)
				}
			})
		}
	}
}

func TestRetryKeyView2AndDetail(t *testing.T) {
	const failed = "ard:executor:failed"
	var calls []holdCall
	m := holdModel(2, &calls, []string{failed})
	m.snap.Queue = []snapshot.QueueItem{{Issue: 7, Title: "t", Role: "engineer"}}
	for i, c := range buildStages(m.snap, m.clock()) {
		for j, cd := range c.Cards {
			if cd.Issue == 7 {
				m.stage, m.card = i, j
			}
		}
	}
	r, _ := press(m, "t")
	if r.confirmHold == nil || r.confirmHold.Label != failed || !r.confirmHold.Release || r.confirmHold.Issue != 7 {
		t.Fatalf("view 2 prompt %+v", r.confirmHold)
	}
	d := holdModel(3, &calls, []string{failed})
	d, _ = press(d, "enter")
	d, _ = press(d, "t")
	if d.confirmHold == nil || d.confirmHold.Label != failed {
		t.Fatalf("detail prompt %+v", d.confirmHold)
	}
	nm, _ := d.Update(tea.WindowSizeMsg{Width: 120, Height: 24})
	out := Render(nm.(Model))
	if !strings.Contains(out, "Retry #7? ard clears executor-failed and the next worker tick picks it up. [y/N]") {
		t.Fatalf("prompt not drawn:\n%s", out)
	}
}

func TestRetryKeyNotFailed(t *testing.T) {
	var calls []holdCall
	m, _ := press(holdModel(3, &calls, []string{"ard:needs-human"}), "t")
	if m.confirmHold != nil || !strings.Contains(m.toast, "#7 has not failed") {
		t.Fatalf("prompt %+v toast %q", m.confirmHold, m.toast)
	}
	m = holdModel(3, &calls, []string{"ard:executor:failed"})
	m.hold = nil
	m, _ = press(m, "t")
	if m.confirmHold != nil || m.toast != "" {
		t.Fatal("t acted without a hold func")
	}
}

func TestRetryToasts(t *testing.T) {
	var calls []holdCall
	m := holdModel(3, &calls, []string{"ard:executor:failed"})
	n, _ := m.Update(holdDoneMsg{n: 7, label: "ard:executor:failed", release: true, line: "retried #7; the next worker tick picks it up"})
	if got := n.(Model).toast; got != "retried #7; the next worker tick picks it up" {
		t.Fatalf("toast %q", got)
	}
	n, _ = m.Update(holdDoneMsg{n: 7, label: "ard:executor:failed", release: true, err: errors.New("boom")})
	if got := n.(Model).toast; got != "retry #7 failed: boom" {
		t.Fatalf("toast %q", got)
	}
}
