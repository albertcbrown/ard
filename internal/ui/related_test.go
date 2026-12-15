package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/snapshot"
	"github.com/charmbracelet/x/ansi"
)

type fakeRelated struct {
	rel   Related
	err   error
	calls []int
}

func (f *fakeRelated) Related(_ context.Context, n int) (Related, error) {
	f.calls = append(f.calls, n)
	return f.rel, f.err
}

func sampleRelated() Related {
	return Related{Rows: []RelatedRow{
		{Kind: RelBlockedBy, Name: "#12", Number: 12, State: "open", Title: "open blocker"},
		{Kind: RelBlockedBy, Name: "#9", Number: 9, State: "closed", Reason: "completed", Title: "closed blocker"},
		{Kind: RelBlockedBy, Name: "acme/lib#4", Repo: "acme/lib", Number: 4, State: "open", Title: "cross-repo blocker"},
		{Kind: RelBlocking, Name: "#20", Number: 20, State: "open", Title: "blocked by this"},
		{Kind: RelParent, Name: "#3", Number: 3, State: "open", Title: "the parent"},
		{Kind: RelSub, Name: "#31", Number: 31, State: "open", Title: "a sub-issue"},
		{Kind: RelPR, Name: "PR#31", Number: 31, PR: true},
	}}
}

func relatedModel(w, h int, rel Related) (Model, *[]string) {
	m := detailModel(w, h, 1)
	m.backStack = []backEntry{{view: 6}}
	m.related = &fakeRelated{rel: rel}
	r := rel
	m.detailRelated, m.detailRelatedFor = &r, 1
	var opened []string
	m.open = func(u string) error { opened = append(opened, u); return nil }
	return m, &opened
}

func relKey(m Model, k string) Model {
	n, _ := m.handleKey(jkeyMsg(k))
	return n
}

func TestRelatedPanelRows(t *testing.T) {
	for _, w := range []int{80, 120} {
		m, _ := relatedModel(w, 50, sampleRelated())
		out := plain(m)
		for _, want := range []string{"Related", "open blocker", "closed (completed)", "acme/lib#4", "blocked by this", "the parent", "a sub-issue", "PR#31"} {
			if !strings.Contains(out, want) {
				t.Errorf("%d cols: missing %q:\n%s", w, want, out)
			}
		}
		checkFrame(t, Render(m), w, 50)
	}
}

func TestRelatedPanelStates(t *testing.T) {
	m, _ := relatedModel(80, 30, Related{})
	if out := plain(m); !strings.Contains(out, "No related issues.") {
		t.Errorf("empty:\n%s", out)
	}
	m.detailRelated = nil
	if out := plain(m); !strings.Contains(out, "loading") {
		t.Errorf("loading:\n%s", out)
	}
	m.detailRelatedErr = "boom"
	if out := plain(m); !strings.Contains(out, "related not loaded: boom") {
		t.Errorf("error:\n%s", out)
	}
	m, _ = relatedModel(80, 30, Related{Rows: sampleRelated().Rows[:1], Err: "sub-issues: boom"})
	if out := plain(m); !strings.Contains(out, "partly loaded") || !strings.Contains(out, "open blocker") {
		t.Errorf("partial:\n%s", out)
	}
}

func TestRelatedLoadOncePerIssue(t *testing.T) {
	m := detailModel(80, 24, 1)
	f := &fakeRelated{rel: sampleRelated()}
	m.related = f
	m, cmd := m.loadDetailRelated()
	if cmd == nil {
		t.Fatal("no load")
	}
	msg := cmd()
	n, _ := m.Update(msg)
	m = n.(Model)
	if m.detailRelated == nil || len(m.detailRelated.Rows) != 7 {
		t.Fatalf("related = %+v", m.detailRelated)
	}
	if _, cmd := m.loadDetailRelated(); cmd != nil {
		t.Error("loaded twice for the same issue")
	}
	m = tick(m) // a snapshot tick reads nothing
	if len(f.calls) != 1 {
		t.Errorf("calls = %v", f.calls)
	}
	// A loader error is shown, not fatal.
	m2 := detailModel(80, 24, 1)
	m2.related = &fakeRelated{err: errors.New("nope")}
	m2, cmd = m2.loadDetailRelated()
	n, _ = m2.Update(cmd())
	if got := n.(Model).detailRelatedErr; got != "nope" {
		t.Errorf("err = %q", got)
	}
}

func TestRelatedNilSourceShowsBlockers(t *testing.T) {
	m := detailModel(80, 30, 1)
	m.snap.Open[0].Blockers = nil
	if strings.Contains(plain(m), "Related") {
		t.Error("panel shown with nothing to show")
	}
}

func TestRelatedFocusAndBounds(t *testing.T) {
	m, _ := relatedModel(80, 30, sampleRelated())
	m = relKey(m, "right")
	if m.detailFocus != focusRelated {
		t.Fatal("right did not focus Related")
	}
	job := m.detailJob
	m = relKey(m, "up")
	if m.relatedSel != 0 {
		t.Errorf("sel = %d at top", m.relatedSel)
	}
	for i := 0; i < 20; i++ {
		m = relKey(m, "down")
	}
	if m.relatedSel != 6 {
		t.Errorf("sel = %d at bottom", m.relatedSel)
	}
	if m.detailJob != job {
		t.Error("down moved the job selection")
	}
	m = relKey(m, "left")
	if m.detailFocus != focusJobs {
		t.Error("left did not focus Jobs")
	}
}

func selectRow(m Model, i int) Model {
	m.detailFocus, m.relatedSel = focusRelated, i
	return m
}

func TestRelatedEnter(t *testing.T) {
	m, opened := relatedModel(80, 30, sampleRelated())
	n := relKey(selectRow(m, 0), "enter")
	if n.detailIssue != 12 || len(n.backStack) != 2 {
		t.Fatalf("enter on issue: issue %d stack %d", n.detailIssue, len(n.backStack))
	}
	if n.detailRelated != nil || n.detailRelatedFor != 0 {
		t.Error("related not reset for the new issue")
	}
	relKey(selectRow(m, 6), "enter") // PR
	relKey(selectRow(m, 2), "enter") // cross-repo
	want := []string{"https://github.com/o/r/pull/31", "https://github.com/acme/lib/issues/4"}
	if fmt.Sprint(*opened) != fmt.Sprint(want) {
		t.Errorf("opened %v, want %v", *opened, want)
	}
	m.open = func(string) error { return errors.New("no browser") }
	if got := relKey(selectRow(m, 6), "enter"); !strings.Contains(got.toast, "could not open") {
		t.Errorf("toast = %q", got.toast)
	}
}

func TestBackStack(t *testing.T) {
	m, _ := relatedModel(80, 30, Related{})
	// A -> B -> C, esc esc -> A.
	m.openRelated(2)
	m.openRelated(3)
	m.closeDetail()
	if m.detailIssue != 2 || !m.detail {
		t.Fatalf("after one esc: %d", m.detailIssue)
	}
	m.closeDetail()
	if m.detailIssue != 1 || !m.detail {
		t.Fatalf("after two esc: %d", m.detailIssue)
	}
	m.closeDetail()
	if m.detail || m.view != 6 {
		t.Fatalf("third esc: detail %v view %d", m.detail, m.view)
	}
}

func TestBackStackLoop(t *testing.T) {
	m, _ := relatedModel(80, 30, Related{})
	m.openRelated(2)
	m.openRelated(1) // A -> B -> A
	if len(m.backStack) != 3 {
		t.Fatalf("stack = %d", len(m.backStack))
	}
	var seen []int
	for i := 0; i < 2; i++ {
		m.closeDetail()
		seen = append(seen, m.detailIssue)
	}
	m.closeDetail()
	if fmt.Sprint(seen) != "[2 1]" || m.detail {
		t.Errorf("seen %v detail %v", seen, m.detail)
	}
}

func TestBackStackRestoresPage(t *testing.T) {
	m, _ := relatedModel(80, 30, Related{})
	m.detailScroll, m.detailJob, m.detailFocus, m.relatedSel = 4, 1, focusRelated, 2
	m.openRelated(2)
	m.closeDetail()
	if m.detailScroll != 4 || m.detailJob != 1 || m.detailFocus != focusRelated || m.relatedSel != 2 {
		t.Errorf("not restored: %d %d %d %d", m.detailScroll, m.detailJob, m.detailFocus, m.relatedSel)
	}
	if m.detailRelatedFor != 0 {
		t.Error("related not marked for reload")
	}
}

func TestNextBlockedReplacesPage(t *testing.T) {
	m, _ := relatedModel(80, 30, Related{})
	before := len(m.backStack)
	m = relKey(m, "j")
	if m.detailIssue == 1 {
		t.Fatal("j did not move")
	}
	if len(m.backStack) != before {
		t.Errorf("j pushed: %d", len(m.backStack))
	}
	m = relKey(m, "esc")
	if m.detail {
		t.Error("one esc after j should return to the list")
	}
}

func TestRelatedEdges(t *testing.T) {
	m, _ := relatedModel(80, 30, Related{})
	m.openRelated(1) // the same issue: no push
	if len(m.backStack) != 1 {
		t.Error("opening the current issue pushed")
	}
	m.backStack = nil
	m.closeDetail() // esc with an empty stack leaves the page
	if m.detail {
		t.Error("esc with empty stack stayed")
	}
}

func TestRelatedGolden(t *testing.T) {
	for _, sz := range [][2]int{{80, 40}, {120, 40}} {
		m, _ := relatedModel(sz[0], sz[1], sampleRelated())
		m.detailFocus, m.relatedSel = focusRelated, 1
		gn := fmt.Sprintf("detail-related-%dx%d", sz[0], sz[1])
		got := ansi.Strip(Render(m)) + "\n"
		p := filepath.Join("testdata", gn+".golden")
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
			t.Errorf("frame differs from %s:\n%s", p, got)
		}
	}
}

func TestWithRelated(t *testing.T) {
	f := &fakeRelated{rel: sampleRelated()}
	m := detailModel(120, 40, 1).WithRelated(f)
	if m.related != RelatedSource(f) {
		t.Fatal("source not set")
	}
	m, cmd := m.loadDetailRelated()
	if cmd == nil {
		t.Fatal("no load")
	}
	n, _ := m.Update(cmd())
	m = n.(Model)
	if len(f.calls) != 1 || f.calls[0] != 1 {
		t.Errorf("calls = %v", f.calls)
	}
	if out := plain(m); !strings.Contains(out, "open blocker") {
		t.Errorf("panel:\n%s", out)
	}
	if m = m.WithRelated(nil); m.related != nil {
		t.Error("nil did not clear the source")
	}
}

func TestBlockerRow(t *testing.T) {
	tests := []struct {
		in   snapshot.Blocker
		want RelatedRow
	}{
		{snapshot.Blocker{Name: "#741", State: "open"}, RelatedRow{Kind: RelBlockedBy, Name: "#741", Number: 741, State: "open"}},
		{snapshot.Blocker{Name: "acme/lib#4", State: "closed", Reason: "completed"}, RelatedRow{Kind: RelBlockedBy, Name: "acme/lib#4", Repo: "acme/lib", Number: 4, State: "closed", Reason: "completed"}},
		{snapshot.Blocker{Name: "nohash"}, RelatedRow{Kind: RelBlockedBy, Name: "nohash"}},
		{snapshot.Blocker{Name: "#abc"}, RelatedRow{Kind: RelBlockedBy, Name: "#abc"}},
		{snapshot.Blocker{Name: "acme/lib#"}, RelatedRow{Kind: RelBlockedBy, Name: "acme/lib#", Repo: "acme/lib"}},
		{snapshot.Blocker{Name: "#12abc"}, RelatedRow{Kind: RelBlockedBy, Name: "#12abc", Number: 12}},
	}
	for _, tc := range tests {
		if got := blockerRow(tc.in); got != tc.want {
			t.Errorf("blockerRow(%+v) = %+v, want %+v", tc.in, got, tc.want)
		}
	}
	m := detailModel(80, 30, 1)
	bl := []snapshot.Blocker{{Name: "#5", State: "open"}, {Name: "o/r#6", State: "closed", Reason: "completed"}}
	m.snap.Open[0].Blockers = bl
	m.related = nil
	rows := m.relatedRows()
	for i, b := range bl {
		if i >= len(rows) || rows[i] != blockerRow(b) {
			t.Fatalf("rows = %+v", rows)
		}
	}
}
