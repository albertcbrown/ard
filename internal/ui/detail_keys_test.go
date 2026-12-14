package ui

import (
	"errors"
	"strings"
	"testing"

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
