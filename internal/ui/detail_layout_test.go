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

var layoutT0 = time.Date(2026, 12, 10, 2, 0, 0, 0, time.UTC)

func layoutJobs(running bool) []snapshot.TimelineEntry {
	c := 0.25
	tl := []snapshot.TimelineEntry{
		{JobID: "j1", Stage: "triage", Role: "lead", Status: "done", Attempt: 1, CostUSD: &c, StartedAt: layoutT0, Duration: 3 * time.Minute},
		{JobID: "j2", Stage: "worker", Role: "engineer", Status: "failed", Attempt: 1, CostUSD: &c, StartedAt: layoutT0.Add(time.Hour), Duration: 12 * time.Minute},
		{JobID: "j3", Stage: "worker", Role: "engineer", Status: "done", Attempt: 2, CostUSD: &c, StartedAt: layoutT0.Add(2 * time.Hour), Duration: 20 * time.Minute, PR: 31},
	}
	if running {
		tl = append(tl, snapshot.TimelineEntry{JobID: "j4", Stage: "review", Role: "code", Status: "running", Attempt: 1, StartedAt: layoutT0.Add(3 * time.Hour)})
	}
	return tl
}

const layoutBody = "Intro line.\n\n## Steps\n- first item\n- second item that is long enough to wrap around the description panel at narrow widths\n1. numbered\n\nEnd."

// layoutModel builds the detail of issue 7 for the named golden case.
func layoutModel(name string, w, h int) Model {
	now := layoutT0.Add(3*time.Hour + 90*time.Second)
	oi := snapshot.OpenIssue{Number: 7, Title: "Detail layout", Labels: []string{"bug", "ard:approved"}, Body: layoutBody, Author: "dana", PR: 31, Timeline: layoutJobs(name == "running")}
	s := snapshot.Snapshot{TakenAt: now}
	closedAt := layoutT0.Add(160 * time.Minute)
	switch name {
	case "open":
		s.Open = []snapshot.OpenIssue{oi}
	case "waiting":
		oi.Block = &snapshot.BlockReason{Code: snapshot.BlockWaiting, Text: "waiting for checks", Clear: "wait"}
		s.Open = []snapshot.OpenIssue{oi}
	case "blocked":
		oi.Block = &snapshot.BlockReason{Code: "needs-human", Text: "a person must look", Clear: "remove ard:needs-human"}
		s.Open = []snapshot.OpenIssue{oi}
	case "running":
		s.Open = []snapshot.OpenIssue{oi}
	case "closed-completed", "closed-notplanned", "closed-nopr":
		ci := snapshot.ClosedIssue{Number: 7, Title: "Detail layout", Body: layoutBody, Labels: []string{"bug"}, Author: "dana", StateReason: "completed", ClosedAt: closedAt, PR: 31}
		if name == "closed-notplanned" {
			ci.StateReason = "not_planned"
		}
		if name == "closed-nopr" {
			ci.PR = 0
		}
		s.ClosedIssues = []snapshot.ClosedIssue{ci}
	case "beyond-window":
	}
	m := model(w, h, s)
	m.now = func() time.Time { return now }
	m.jobs = &fakeJobs{}
	m.openDetail(7)
	if strings.HasPrefix(name, "closed") || name == "beyond-window" {
		var jl []IssueJob
		for _, t := range layoutJobs(false) {
			j := IssueJob{JobID: t.JobID, Stage: t.Stage, Role: t.Role, Status: t.Status, Attempt: t.Attempt, Start: t.StartedAt, Duration: t.Duration, CostUSD: t.CostUSD, PR: t.PR}
			if name == "closed-nopr" {
				j.PR = 0
			}
			jl = append(jl, j)
		}
		if name == "closed-nopr" {
			jl = jl[:2]
		}
		m.detailJobs, m.detailJobsFor = jl, 7
	}
	return m
}

func TestDetailLayoutGolden(t *testing.T) {
	for _, name := range []string{"open", "waiting", "blocked", "running", "closed-completed", "closed-notplanned", "closed-nopr", "beyond-window"} {
		for _, sz := range [][2]int{{80, 24}, {120, 40}} {
			m := layoutModel(name, sz[0], sz[1])
			gn := fmt.Sprintf("detail-%s-%dx%d", name, sz[0], sz[1])
			t.Run(gn, func(t *testing.T) {
				out := Render(m)
				checkFrame(t, out, m.width, m.height)
				got := ansi.Strip(out) + "\n"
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
			})
		}
	}
}

func TestDetailJobsOldestFirst(t *testing.T) {
	m := layoutModel("open", 120, 40)
	out := ansi.Strip(Render(m))
	i1, i2, i3 := strings.Index(out, "triage:lead"), strings.Index(out, "worker:engineer"), strings.LastIndex(out, "worker:engineer")
	if !(i1 > 0 && i1 < i2 && i2 < i3) {
		t.Fatalf("not oldest first:\n%s", out)
	}
}

func TestDetailSelectsRunningElseNewest(t *testing.T) {
	jl := []IssueJob{{JobID: "a", Status: "done"}, {JobID: "b", Status: "running"}, {JobID: "c", Status: "done"}}
	if got := defaultJobSel(jl); got != 1 {
		t.Errorf("running middle: %d", got)
	}
	if got := defaultJobSel(jl[:1]); got != 0 {
		t.Errorf("single: %d", got)
	}
	jl[1].Status = "done"
	if got := defaultJobSel(jl); got != 2 {
		t.Errorf("none running: %d", got)
	}
	if got := defaultJobSel(nil); got != 0 {
		t.Errorf("empty: %d", got)
	}
	// The sentinel resolves once the jobs load.
	m := layoutModel("open", 120, 40)
	if m.detailJob != -1 || m.jobSel() != 2 {
		t.Fatalf("on open: detailJob %d sel %d", m.detailJob, m.jobSel())
	}
	loaded := []IssueJob{{JobID: "a", Status: "done"}, {JobID: "b", Status: "running"}, {JobID: "c", Status: "done"}}
	m.detailJobsFor = 7
	m.onIssueJobsLoaded(issueJobsLoadedMsg{issue: 7, jobs: loaded})
	if m.jobSel() != 1 {
		t.Errorf("after load: %d", m.jobSel())
	}
	m, _ = press2(m, tea.KeyPressMsg{Code: tea.KeyDown})
	if m.detailJob != 2 {
		t.Errorf("down from the running row: %d", m.detailJob)
	}
}

func TestOpenJobMapsRowToJobID(t *testing.T) {
	for _, name := range []string{"open", "closed-completed"} {
		for row, want := range map[int]string{0: "j1", 2: "j3"} {
			m := layoutModel(name, 120, 40)
			m.detailJob = row
			cmd := m.openJob()
			if cmd == nil || m.jobID != want {
				t.Errorf("%s row %d: job %q, want %q", name, row, m.jobID, want)
			}
		}
	}
}

func TestJobPageEscRestoresRow(t *testing.T) {
	m := layoutModel("open", 120, 40)
	m, _ = press2(m, tea.KeyPressMsg{Code: tea.KeyUp})
	m, _ = press2(m, tea.KeyPressMsg{Code: tea.KeyUp}) // row 0
	m, _ = press2(m, tea.KeyPressMsg{Code: tea.KeyDown})
	if m.detailJob != 1 {
		t.Fatalf("row %d", m.detailJob)
	}
	m, _ = press(m, "enter")
	if !m.jobPage || m.jobID != "j2" {
		t.Fatalf("job page %v id %q", m.jobPage, m.jobID)
	}
	m, _ = press(m, "esc")
	if m.jobPage || m.detailJob != 1 {
		t.Fatalf("after esc: page %v row %d", m.jobPage, m.detailJob)
	}
	if !strings.Contains(ansi.Strip(Render(m)), "▸ 2 ") {
		t.Errorf("row 2 not marked:\n%s", ansi.Strip(Render(m)))
	}
}

func TestRunningDurationLive(t *testing.T) {
	now := layoutT0.Add(time.Hour)
	jl := []IssueJob{{JobID: "r", Stage: "worker", Role: "engineer", Status: "running", Attempt: 1, Start: now.Add(-90 * time.Second)}}
	rows := ansi.Strip(strings.Join(jobRows(jl, 0, 70, 5, "▸", now), "\n"))
	if !strings.Contains(rows, "1m30s") || !strings.Contains(rows, "—") {
		t.Errorf("rows:\n%s", rows)
	}
	rows = ansi.Strip(strings.Join(jobRows(jl, 0, 70, 5, "▸", now.Add(60*time.Second)), "\n"))
	if !strings.Contains(rows, "2m30s") {
		t.Errorf("duration did not grow:\n%s", rows)
	}
}

func TestDescAllKeepsStructure(t *testing.T) {
	body := "# Head\n\nplain \x1b[31mred\x1b[0m\x01 text\n- item one that is long enough to wrap onto a second line\n1. numbered\n\n\nend\x1b]0;x\x07"
	got := descAll(body, 24)
	plain := make([]string, len(got))
	for i, l := range got {
		plain[i] = ansi.Strip(l)
	}
	all := strings.Join(plain, "\n")
	if strings.ContainsAny(all, "\x1b\x01") || strings.Contains(all, "31m") {
		t.Fatalf("escape kept: %q", all)
	}
	for _, want := range []string{"# Head\n\nplain red text\n- item one", "\n1. numbered\n\n\nend"} {
		if !strings.Contains(all, want) {
			t.Errorf("missing %q in:\n%s", want, all)
		}
	}
	for i, l := range plain {
		if strings.HasPrefix(l, "- item one") && !strings.HasPrefix(plain[i+1], "  ") {
			t.Errorf("no hanging indent: %q", plain[i+1])
		}
	}
}

func TestDetailClosedStateReasons(t *testing.T) {
	now := layoutT0
	for reason, want := range map[string]string{"completed": "closed as completed", "not_planned": "closed as not planned", "weird": "closed ·"} {
		got := closedText(snapshot.ClosedIssue{StateReason: reason, ClosedAt: now.Add(-time.Hour)}, true, nil, now)
		if !strings.HasPrefix(got, want) || !strings.Contains(got, "1h 0m ago") {
			t.Errorf("%s: %q", reason, got)
		}
	}
}

func TestDetailJobsEdgeCases(t *testing.T) {
	m := layoutModel("closed-completed", 80, 24)
	m.detailJobs = []IssueJob{}
	out := ansi.Strip(Render(m))
	if !strings.Contains(out, "no jobs recorded") {
		t.Errorf("zero jobs:\n%s", out)
	}
	m = layoutModel("closed-completed", 80, 24)
	m.detailJobs, m.detailJobsErr = nil, "db down"
	if out := ansi.Strip(Render(m)); !strings.Contains(out, "db down") {
		t.Errorf("error not shown:\n%s", out)
	}
	m = layoutModel("open", 80, 24) // no loaded jobs: the snapshot timeline
	m.jobs = nil
	if len(detailJobList(m)) != 3 {
		t.Error("nil source must fall back to the timeline")
	}
	m.detailJobs, m.detailJobsFor = make([]IssueJob, 150), 7
	m.detailJob = 140
	checkFrame(t, Render(m), 80, 24)
	m = layoutModel("beyond-window", 80, 24)
	m.snap.Finished = []snapshot.FinishedView{{Issue: 7, Title: strings.Repeat("long ", 60)}}
	checkFrame(t, Render(m), 80, 24)
	m = layoutModel("beyond-window", 80, 24)
	m.detailJobs = nil
	if out := ansi.Strip(Render(m)); !strings.Contains(out, "no longer open") {
		t.Errorf("nothing known:\n%s", out)
	}
}
