package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/snapshot"
)

func pageModel(w, h, jobs int, body string, labels ...string) Model {
	t0 := time.Date(2026, 12, 10, 2, 0, 0, 0, time.UTC)
	c := 0.5
	oi := snapshot.OpenIssue{Number: 7, Title: "page", Labels: labels, Body: body}
	for i := 0; i < jobs; i++ {
		oi.Timeline = append(oi.Timeline, snapshot.TimelineEntry{
			JobID: fmt.Sprint("j", i), Stage: "worker", Role: "engineer", Status: "done", Attempt: i + 1, CostUSD: &c,
			StartedAt: t0.Add(time.Duration(i) * time.Hour), Duration: time.Duration(i+1) * time.Minute,
		})
	}
	s := snapshot.Snapshot{TakenAt: t0.Add(30 * time.Hour), Open: []snapshot.OpenIssue{oi}}
	m := model(w, h, s)
	m.openDetail(7)
	return m
}

func longBody() string {
	var b strings.Builder
	for i := 1; i <= 40; i++ {
		fmt.Fprintf(&b, "line %d of the description which is long enough to wrap around at eighty columns wide\n", i)
	}
	return b.String()
}

func TestDetailBodyCleaned(t *testing.T) {
	m := pageModel(120, 40, 1, "hi \x1b[31mred\x1b[0m \x1b]0;title\x07 there\x1b]8;;http://x\x07", "ard:x\x1b[2J")
	out := Render(m)
	if strings.Contains(out, "\x1b[31m") || strings.Contains(out, "\x1b]") || strings.Contains(out, "\x1b[2J") || strings.Contains(out, "title") {
		t.Fatalf("escape sequence reached the frame:\n%q", out)
	}
	if !strings.Contains(ansi.Strip(out), "red") {
		t.Error("body text missing")
	}
}

func TestSortLabelsArdFirst(t *testing.T) {
	got := sortLabels([]string{"bug", "ard:pending", "docs", "ard:approved"})
	want := []string{"ard:pending", "ard:approved", "bug", "docs"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got %v", got)
	}
	out := ansi.Strip(Render(pageModel(120, 40, 0, "", "bug", "ard:pending")))
	if strings.Index(out, "ard:pending") > strings.Index(out, "bug") {
		t.Error("ard: label not first in frame")
	}
}

func TestDetailJobsOldestFirstAndSelect(t *testing.T) {
	m := pageModel(120, 40, 3, "")
	out := ansi.Strip(Render(m))
	i3, i1 := strings.Index(out, "worker:engineer"), strings.LastIndex(out, "worker:engineer")
	if i3 == i1 || !strings.Contains(out, "▸ 3 ") {
		t.Fatalf("jobs: %s", out)
	}
	for _, k := range []string{"down", "down", "down", "up", "up", "up", "up"} {
		m, _ = press2(m, tea.KeyPressMsg{Code: map[string]rune{"down": tea.KeyDown, "up": tea.KeyUp}[k]})
	}
	if m.detailJob != 0 {
		t.Errorf("clamp at top: %d", m.detailJob)
	}
	for i := 0; i < 5; i++ {
		m, _ = press2(m, tea.KeyPressMsg{Code: tea.KeyDown})
	}
	if m.detailJob != 2 {
		t.Errorf("clamp at bottom: %d", m.detailJob)
	}
	// oldest first: the first row is the earliest start (02:00 UTC, 18:00 in the pinned PST zone).
	if a, b := strings.Index(out, "20:00"), strings.Index(out, "18:00"); a < 0 || b < 0 || b > a {
		t.Error("jobs not oldest first")
	}
}

func TestDetailScrollBody(t *testing.T) {
	m := pageModel(120, 40, 0, longBody())
	if !strings.Contains(ansi.Strip(Render(m)), "line 1 ") {
		t.Fatal("first line missing")
	}
	m, _ = press2(m, tea.KeyPressMsg{Code: tea.KeyPgDown})
	if m.detailScroll != 5 {
		t.Fatalf("scroll %d", m.detailScroll)
	}
	if strings.Contains(ansi.Strip(Render(m)), "line 1 ") {
		t.Error("window did not move")
	}
	for i := 0; i < 100; i++ {
		m, _ = press2(m, tea.KeyPressMsg{Code: tea.KeyPgDown})
	}
	Render(m) // must not panic past the end
	for i := 0; i < 100; i++ {
		m, _ = press2(m, tea.KeyPressMsg{Code: tea.KeyPgUp})
	}
	if m.detailScroll != 0 {
		t.Errorf("clamp at top: %d", m.detailScroll)
	}
}

func TestDetailOpenURLEnterEsc(t *testing.T) {
	m := pageModel(120, 40, 2, "x")
	var opened []string
	m.open = func(u string) error { opened = append(opened, u); return nil }
	m, _ = press(m, "o")
	if len(opened) != 1 || opened[0] != IssueURL(m.Repo, 7) {
		t.Errorf("opened %v", opened)
	}
	m.open = nil
	m, _ = press(m, "o")
	before := Render(m)
	m, _ = press(m, "enter")
	if Render(m) != before || !m.detail {
		t.Error("enter must be inert")
	}
	m, _ = press(m, "esc")
	if m.detail {
		t.Error("esc must close")
	}
}

func TestDetailEdgeCases(t *testing.T) {
	for _, sz := range [][2]int{{18, 8}, {80, 24}} {
		checkFrame(t, Render(pageModel(sz[0], sz[1], 0, "")), sz[0], sz[1])
		checkFrame(t, Render(pageModel(sz[0], sz[1], 30, longBody(), "ard:a")), sz[0], sz[1])
	}
}

func TestDetailPageGolden(t *testing.T) {
	cases := map[string]Model{
		"detail-page-longbody-120x40": pageModel(120, 40, 2, longBody(), "bug", "ard:approved"),
		"detail-page-longbody-80x24":  pageModel(80, 24, 2, longBody(), "bug", "ard:approved"),
		"detail-desc-focused-80x24":   kp(pageModel(80, 24, 2, longBody(), "bug"), tea.KeyRight, tea.KeyPgDown),
		"detail-desc-focused-160x40":  kp(pageModel(160, 40, 2, longBody(), "bug"), tea.KeyRight, tea.KeyPgDown),
		"detail-desc-page-80x24":      kp(pageModel(80, 24, 2, longBody(), "bug"), tea.KeyRight, tea.KeyEnter, tea.KeyPgDown),
		"detail-desc-page-160x40":     kp(pageModel(160, 40, 2, longBody(), "bug"), tea.KeyRight, tea.KeyEnter, tea.KeyPgDown),
		"detail-page-manyjobs-120x40": pageModel(120, 40, 25, "short body", "ard:approved"),
		"detail-page-manyjobs-80x24":  pageModel(80, 24, 25, "short body", "ard:approved"),
	}
	for name, m := range cases {
		t.Run(name, func(t *testing.T) {
			out := Render(m)
			checkFrame(t, out, m.width, m.height)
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
				t.Errorf("frame differs from %s:\n%s", p, got)
			}
		})
	}
}
