package ui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/snapshot"
)

// actionModel is the issue page of #1 (open, with a PR) with controls, approve
// and a recording opener. #902 is closed (in the closed cache, with a PR).
func actionModel(opened *[]string, openErr error) Model {
	m := detailModel(120, 30, 1)
	m.snap.Open[0].PR = 77
	m.snap.ClosedIssues = []snapshot.ClosedIssue{{Number: 902, Title: "done", PR: 88}, {Number: 903, Title: "no pr"}}
	m = m.WithHold(func(int, string, bool) (string, error) { return "ok", nil })
	m = m.WithApprove(func(int) (string, error) { return "ok", nil })
	m.open = func(u string) error { *opened = append(*opened, u); return openErr }
	return m
}

func TestDetailOpenKeys(t *testing.T) {
	var got []string
	m := actionModel(&got, nil)
	m, _ = press(m, "o")
	if len(got) != 1 || got[0] != IssueURL(m.Repo, 1) || m.toast != "opened #1 in the browser" {
		t.Fatalf("o: %v %q", got, m.toast)
	}
	m, _ = press(m, "O")
	if len(got) != 2 || got[1] != PRURL(m.Repo, 77) {
		t.Fatalf("O: %v", got)
	}
	// A closed issue with a PR opens it too.
	m.detailIssue = 902
	m, _ = press(m, "O")
	if len(got) != 3 || got[2] != PRURL(m.Repo, 88) {
		t.Fatalf("O closed: %v", got)
	}
	// No PR: toast, opener not called.
	m.detailIssue = 903
	m, _ = press(m, "O")
	if len(got) != 3 || !strings.Contains(m.toast, "has no pull request") {
		t.Fatalf("O no pr: %v %q", got, m.toast)
	}
}

func TestDetailOpenFailureToast(t *testing.T) {
	var got []string
	m := actionModel(&got, errors.New("no opener"))
	for _, k := range []string{"o", "O"} {
		m, _ = press(m, k)
		if !strings.HasPrefix(m.toast, "could not open the browser: https://") {
			t.Errorf("%s: toast %q", k, m.toast)
		}
	}
	if m.toast != "could not open the browser: "+PRURL(m.Repo, 77) {
		t.Errorf("toast %q", m.toast)
	}
}

func TestDetailActionKeysByState(t *testing.T) {
	var got []string
	base := actionModel(&got, nil)
	failed := base
	failed.snap.Open = append([]snapshot.OpenIssue(nil), base.snap.Open...)
	failed.snap.Open[0].Labels = append(append([]string(nil), base.snap.Open[0].Labels...), "ard:executor:failed", "ard:hold")
	waiting := base
	waiting.snap.Queue = []snapshot.QueueItem{{Issue: 1, Role: "engineer"}}

	// approve
	if m, _ := press(waiting, "a"); m.confirmApprove == nil {
		t.Error("a on a waiting plan: no prompt")
	}
	if m, _ := press(base, "a"); m.confirmApprove != nil || !strings.Contains(m.toast, "no plan waiting") {
		t.Errorf("a on open: %q", m.toast)
	}
	closed := base
	closed.detailIssue = 902
	for _, k := range []string{"a", "t", "h", "H"} {
		m, _ := press(closed, k)
		if m.toast != "#902 is closed" || m.confirmApprove != nil || m.confirmHold != nil {
			t.Errorf("%s on closed: toast %q", k, m.toast)
		}
	}
	// retry
	if m, _ := press(failed, "t"); m.confirmHold == nil || !m.confirmHold.Release {
		t.Error("t on failed: no release prompt")
	}
	if m, _ := press(base, "t"); m.confirmHold != nil || !strings.Contains(m.toast, "has not failed") {
		t.Errorf("t on open: %q", m.toast)
	}
	// hold toggles
	if m, _ := press(base, "h"); m.confirmHold == nil || m.confirmHold.Label != "ard:needs-human" {
		t.Errorf("h: %+v", m.confirmHold)
	}
	if m, _ := press(failed, "H"); m.confirmHold == nil || !m.confirmHold.Release {
		t.Errorf("H with label set: %+v", m.confirmHold)
	}
	// controls off: inert
	off := base
	off.hold, off.approve = nil, nil
	for _, k := range []string{"a", "t", "h", "H"} {
		if m, _ := press(off, k); m.confirmHold != nil || m.confirmApprove != nil || m.toast != "" {
			t.Errorf("%s without controls must be inert", k)
		}
	}
}

func TestDetailApproveConfirm(t *testing.T) {
	var got []string
	var ran []int
	m := actionModel(&got, nil)
	m.snap.Queue = []snapshot.QueueItem{{Issue: 1, Role: "engineer"}}
	m = m.WithApprove(func(n int) (string, error) { ran = append(ran, n); return "ok", nil })
	m, _ = press(m, "a")
	m, _ = press(m, "n")
	if len(ran) != 0 || m.confirmApprove != nil {
		t.Fatal("n must cancel")
	}
	m, _ = press(m, "a")
	_, cmd := press(m, "y")
	if cmd == nil {
		t.Fatal("y gave no command")
	}
	cmd()
	if len(ran) != 1 || ran[0] != 1 {
		t.Fatalf("approve calls %v", ran)
	}
}

func TestListHoldRefusesClosed(t *testing.T) {
	m := listModel(120, 30)
	m.hold = func(int, string, bool) (string, error) { t.Fatal("callback"); return "", nil }
	m.il.state = ilClosed
	m, _ = press(m, "H")
	if m.confirmHold != nil || !strings.HasSuffix(m.toast, " is closed") {
		t.Errorf("toast %q", m.toast)
	}
}

func kp(m Model, codes ...rune) Model {
	for _, c := range codes {
		k := tea.KeyPressMsg{Code: c}
		if c >= 'a' && c <= 'z' {
			k.Text = string(c)
		}
		m, _ = press2(m, k)
	}
	return m
}

func TestDescFocusCycle(t *testing.T) {
	m := pageModel(120, 40, 2, longBody())
	m.related = nil
	if got := m.focusOrder(); len(got) != 2 {
		t.Fatalf("no related rows: order %v", got)
	}
	m = kp(m, tea.KeyRight)
	if m.detailFocus != focusDesc {
		t.Fatalf("right: focus %d", m.detailFocus)
	}
	m = kp(m, tea.KeyRight)
	if m.detailFocus != focusJobs {
		t.Fatalf("wrap: focus %d", m.detailFocus)
	}
	m = kp(m, tea.KeyLeft)
	if m.detailFocus != focusDesc {
		t.Fatalf("left wrap: focus %d", m.detailFocus)
	}
	empty := pageModel(120, 40, 2, "  ")
	if got := empty.focusOrder(); len(got) != 1 {
		t.Fatalf("empty body focusable: %v", got)
	}
}

func TestDescScrollKeys(t *testing.T) {
	m := kp(pageModel(120, 40, 0, longBody()), tea.KeyRight)
	win := m.descWin()
	m = kp(m, tea.KeyDown)
	if m.detailScroll != 1 {
		t.Fatalf("down: %d", m.detailScroll)
	}
	m = kp(m, tea.KeyUp, tea.KeyUp)
	if m.detailScroll != 0 {
		t.Fatalf("up clamp: %d", m.detailScroll)
	}
	m = kp(m, tea.KeyPgDown)
	if m.detailScroll != win-1 {
		t.Fatalf("page: %d want %d", m.detailScroll, win-1)
	}
	m = kp(m, tea.KeyEnd)
	n := len(m.descText(longBody(), descWidth(m.width)))
	if m.detailScroll != n-win {
		t.Fatalf("end: %d want %d", m.detailScroll, n-win)
	}
	out := ansi.Strip(Render(m))
	if !strings.Contains(out, "line 40 ") || strings.Contains(out, "↓ more") {
		t.Errorf("last line not reachable:\n%s", out)
	}
	m = kp(m, tea.KeyHome)
	if m.detailScroll != 0 {
		t.Fatalf("home: %d", m.detailScroll)
	}
	// Jobs focused: paging is five lines; home, end and f are inert.
	j := pageModel(120, 40, 0, longBody())
	j = kp(j, tea.KeyPgDown)
	if j.detailScroll != 5 {
		t.Fatalf("jobs focus paging: %d", j.detailScroll)
	}
	j = kp(j, tea.KeyEnd, tea.KeyHome, 'f')
	if j.detailScroll != 5 || j.descFull {
		t.Fatalf("inert keys moved: %d %v", j.detailScroll, j.descFull)
	}
}

func TestDescScrolledTitle(t *testing.T) {
	m := kp(pageModel(80, 24, 2, longBody()), tea.KeyRight, tea.KeyPgDown)
	out := ansi.Strip(Render(m))
	if !strings.Contains(out, "▸ Description · ") || !strings.Contains(out, " of ") || !strings.Contains(out, "↓ more") {
		t.Errorf("title:\n%s", out)
	}
	m.ascii = true
	out = ansi.Strip(Render(m))
	if !strings.Contains(out, "> Description - ") || !strings.Contains(out, "v more") {
		t.Errorf("ascii title:\n%s", out)
	}
}

func TestDescFullPage(t *testing.T) {
	m := kp(pageModel(80, 24, 2, longBody()), tea.KeyRight, tea.KeyPgDown)
	at := m.detailScroll
	for _, open := range []rune{tea.KeyEnter, 'f'} {
		o := kp(m, open)
		if !o.descFull {
			t.Fatalf("%q did not open", open)
		}
		out := ansi.Strip(Render(o))
		checkFrame(t, Render(o), 80, 24)
		if !strings.Contains(out, "esc back") {
			t.Errorf("no hint:\n%s", out)
		}
		s := o.descFullScroll
		o = kp(o, tea.KeyLeft, tea.KeyRight, tea.KeyEnter, 'j', 'k', 'a', 't', 'h')
		if !o.descFull || o.descFullScroll != s || o.detailFocus != focusDesc || o.confirmHold != nil || o.confirmApprove != nil {
			t.Fatalf("keys not inert in reader")
		}
		o = kp(o, tea.KeyEnd)
		if !strings.Contains(ansi.Strip(Render(o)), "line 40 ") {
			t.Error("end does not show the last line")
		}
		for _, back := range []rune{tea.KeyEscape, 'f'} {
			c := kp(o, back)
			if c.descFull || c.detailFocus != focusDesc || c.detailScroll != at || !c.detail {
				t.Fatalf("%q: back state full=%v focus=%d scroll=%d", back, c.descFull, c.detailFocus, c.detailScroll)
			}
		}
	}
}

func TestDescFocusFallbackOnRefresh(t *testing.T) {
	m := kp(pageModel(120, 40, 1, longBody()), tea.KeyRight)
	m = kp(m, tea.KeyEnter)
	m.snap.Open[0].Body = ""
	m = kp(m, tea.KeyDown)
	if m.detailFocus != focusJobs || m.descFull {
		t.Fatalf("focus %d full %v", m.detailFocus, m.descFull)
	}
}

func TestDescCutBodyAndHostile(t *testing.T) {
	body := strings.Repeat("x\n", 2100) + "\x1b[31mred\x1b]0;evil\x07"
	m := kp(pageModel(80, 24, 0, body), tea.KeyRight, tea.KeyEnter, tea.KeyEnd)
	out := Render(m)
	if !strings.Contains(ansi.Strip(out), "the rest is not kept here; o opens the issue on GitHub") {
		t.Errorf("no cut line:\n%s", ansi.Strip(out))
	}
	if strings.Contains(out, "\x1b]0;") || strings.Contains(out, "evil") {
		t.Error("escape sequence in reader")
	}
	big := strings.Repeat("a", 16*1024)
	if got := pageModel(80, 24, 0, big).descText(big, 70); !strings.Contains(ansi.Strip(got[len(got)-1]), "not kept") {
		t.Error("16 KB cut not reported")
	}
}
