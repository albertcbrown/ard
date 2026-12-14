package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/albertcbrown/ard/internal/keymap"
	"github.com/charmbracelet/x/ansi"
)

type fakeJobs struct {
	facts JobFacts
	files []JobFile
	text  map[string]string
	err   error
	ferr  error
	calls []string
	// issueJobs is what IssueJobs returns; issueCalls counts its calls.
	issueJobs  []IssueJob
	issueErr   error
	issueCalls []int
	prompt     JobPrompt
	perr       error
}

func (f *fakeJobs) Prompt(_ context.Context, id string) (JobPrompt, error) {
	return f.prompt, f.perr
}

func (f *fakeJobs) IssueJobs(_ context.Context, n int) ([]IssueJob, error) {
	f.issueCalls = append(f.issueCalls, n)
	return f.issueJobs, f.issueErr
}

func (f *fakeJobs) Job(_ context.Context, id string) (JobFacts, []JobFile, error) {
	return f.facts, f.files, f.err
}

func (f *fakeJobs) File(_ context.Context, id, p string) (string, bool, error) {
	f.calls = append(f.calls, p)
	if !strings.HasPrefix(p, ".ard/7/") {
		return "", false, errors.New("path rejected")
	}
	c, ok := f.text[p]
	return c, ok, f.ferr
}

func baseJobs() *fakeJobs {
	c := 0.42
	t0 := time.Date(2026, 12, 10, 4, 0, 0, 0, time.UTC)
	return &fakeJobs{
		facts: JobFacts{ID: "01JOBID", Stage: "worker", Role: "engineer", Status: "failed", Attempt: 3, Start: t0, End: t0.Add(7 * time.Minute),
			Duration: 7 * time.Minute, CostUSD: &c, Tokens: &JobTokens{Input: 100, Output: 200, CacheWrite: 3, CacheRead: 4},
			FailReason: "tests failed", Branch: "ard/7-x", PR: 9},
		files: []JobFile{
			{Label: "close-out", Path: ".ard/7/worker-engineer.md", Present: true},
			{Label: "log", Path: ".ard/7/logs/worker-engineer-20261210T040000.000Z.log", Present: true},
			{Label: "prompt", Present: true},
			{Label: "costs", Path: ".ard/7/costs/01JOBID.json", Present: true},
		},
		prompt: JobPrompt{RolePrompt: "You are the engineer.\nBe brief.", RolePromptOK: true,
			UserMessage: "You are the ard worker role \"engineer\" for issue #7.", Inputs: []string{".ard-input/7/issue.md", ".ard-input/7/comments.md"},
			Note: "user message partly rebuilt"},
		text: map[string]string{
			".ard/7/worker-engineer.md":                            "# done\nline two",
			".ard/7/logs/worker-engineer-20261210T040000.000Z.log": "redacted log line",
			".ard/7/costs/01JOBID.json":                            "{}",
		},
	}
}

// jrun feeds msgs produced by cmd back into the model, to a fixpoint. Batches
// are run in order; messages other than job page loads are dropped.
func jrun(m Model, cmd tea.Cmd) Model {
	queue := []tea.Cmd{cmd}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		if c == nil {
			continue
		}
		msg := c()
		if b, ok := msg.(tea.BatchMsg); ok {
			queue = append(queue, b...)
			continue
		}
		switch msg.(type) {
		case jobLoadedMsg, fileLoadedMsg, promptLoadedMsg, jobAgentLogMsg:
		default:
			continue
		}
		next, c2 := m.Update(msg)
		m = next.(Model)
		queue = append(queue, c2)
	}
	return m
}

func jpress(m Model, key string) (Model, tea.Cmd) {
	switch key {
	case "enter":
		return m.handleKey(tea.KeyPressMsg{Code: tea.KeyEnter})
	case "esc":
		return m.handleKey(tea.KeyPressMsg{Code: tea.KeyEscape})
	case "down":
		return m.handleKey(tea.KeyPressMsg{Code: tea.KeyDown})
	case "pgdown":
		return m.handleKey(tea.KeyPressMsg{Code: tea.KeyPgDown})
	case "pgup":
		return m.handleKey(tea.KeyPressMsg{Code: tea.KeyPgUp})
	}
	r := []rune(key)
	return m.handleKey(tea.KeyPressMsg{Code: r[0], Text: key})
}

func jobModel(w, h int, src JobSource) Model {
	m := pageModel(w, h, 3, "body").WithJobs(src)
	m.detailJob, m.detailJobsFor = 2, 7 // the detail's issue jobs are not under test here
	return m
}

func openedJob(t *testing.T, w, h int, src JobSource) Model {
	t.Helper()
	m, cmd := press(jobModel(w, h, src), "enter")
	if !m.jobPage || cmd == nil {
		t.Fatal("enter did not open the job page")
	}
	return jrun(m, cmd)
}

func TestJobPageFacts(t *testing.T) {
	out := ansi.Strip(Render(openedJob(t, 120, 40, baseJobs())))
	for _, want := range []string{"01JOBID", "worker:engineer", "failed", "attempt 3", "20:00:00", "20:07:00", "7m00s", "$0.42", "in 100", "cache read 4", "tests failed", "ard/7-x", "/pull/9", ".ard/7/worker-engineer.md", ".ard/7/costs/01JOBID.json"} {
		if !strings.Contains(out, want) {
			t.Errorf("frame lacks %q:\n%s", want, out)
		}
	}
	src := baseJobs()
	src.facts.CostUSD, src.facts.Tokens, src.facts.FailReason, src.facts.PR = nil, nil, "", 0
	out = ansi.Strip(Render(openedJob(t, 120, 40, src)))
	if !strings.Contains(out, "Cost      -") || strings.Contains(out, "Failed") || strings.Contains(out, "/pull/") {
		t.Errorf("nil facts:\n%s", out)
	}
}

func TestJobPageEnterEsc(t *testing.T) {
	m := openedJob(t, 120, 40, baseJobs())
	m, cmd := press(m, "enter") // open the close-out
	m = jrun(m, cmd)
	if !m.jobView || !strings.Contains(ansi.Strip(Render(m)), "line two") {
		t.Fatal("file view not open")
	}
	m, _ = press(m, "esc")
	if m.jobView || !m.jobPage {
		t.Fatal("first esc must close the file view only")
	}
	m, _ = press(m, "esc")
	if m.jobPage || !m.detail || m.detailJob != 2 {
		t.Fatalf("second esc: jobPage=%v detail=%v detailJob=%d", m.jobPage, m.detail, m.detailJob)
	}
	if !strings.Contains(ansi.Strip(Render(m)), "▸ 3 ") {
		t.Errorf("selected row not marked:\n%s", ansi.Strip(Render(m)))
	}
}

func TestJobPageInert(t *testing.T) {
	m := pageModel(120, 40, 3, "b") // no source
	m, cmd := press(m, "enter")
	if m.jobPage || cmd != nil {
		t.Error("enter without a source must be inert")
	}
	m = pageModel(120, 40, 0, "b").WithJobs(baseJobs())
	m.detailJobsFor = 7 // already loaded: only enter is under test
	m, cmd = press(m, "enter")
	if m.jobPage || cmd != nil {
		t.Error("enter without jobs must be inert")
	}
	m = jobModel(120, 40, baseJobs())
	m.jobPage = true // loading state and an error state must draw
	checkFrame(t, Render(m), 120, 40)
	src := baseJobs()
	src.err = errors.New("job x: not found\x1b[31m")
	out := Render(openedJob(t, 120, 40, src))
	checkFrame(t, out, 120, 40)
	if !strings.Contains(ansi.Strip(out), "cannot load job") || strings.Contains(out, "\x1b[31m") {
		t.Errorf("error state:\n%s", out)
	}
}

func TestJobLogNoRedactedCopy(t *testing.T) {
	src := baseJobs()
	src.files[1] = JobFile{Label: "log", Present: false, Note: "raw secret"}
	m := openedJob(t, 120, 40, src)
	if out := ansi.Strip(Render(m)); !strings.Contains(out, NoRedactedCopy) || strings.Contains(out, "raw secret") {
		t.Errorf("list:\n%s", out)
	}
	m, _ = press(m, "down")
	m, cmd := press(m, "enter")
	m = jrun(m, cmd)
	if out := ansi.Strip(Render(m)); !strings.Contains(out, NoRedactedCopy) {
		t.Errorf("view:\n%s", out)
	}
	if len(src.calls) != 0 {
		t.Errorf("source called: %v", src.calls)
	}
}

func TestJobFileUntrusted(t *testing.T) {
	src := baseJobs()
	long := strings.Repeat("日本語🎉x", 300)
	src.text[".ard/7/worker-engineer.md"] = "a\x1b[31mred\x1b[0m \x1b]0;TITLE\x07 b\r\n\x1b]8;;http://x\x07link\u202eevil\u009b31m\tc\x00d\n" + long
	src.facts.FailReason = "bad\x1b[2Jreason\u202e"
	src.facts.Branch = "br\x1b]0;T\x07anch"
	src.files[0].Label = "close\x1b[1mout"
	m := openedJob(t, 120, 40, src)
	page := Render(m)
	m, cmd := press(m, "enter")
	m = jrun(m, cmd)
	for _, out := range []string{page, Render(m)} {
		checkFrame(t, out, 120, 40)
		plain := ansi.Strip(out)
		for _, bad := range []string{"\x1b", "\u202e", "\u009b", "\r", "\x00", "TITLE"} {
			if strings.Contains(plain, bad) {
				t.Errorf("frame contains %q", bad)
			}
		}
		for _, bad := range []string{"[31m", "[2J", "http://x"} {
			if strings.Contains(plain, bad) {
				t.Errorf("sequence remnant %q:\n%s", bad, plain)
			}
		}
	}
	if !strings.Contains(ansi.Strip(Render(m)), "redlink") && !strings.Contains(ansi.Strip(Render(m)), "red") {
		t.Error("text missing")
	}
	// A very long line is cut to the width.
	checkFrame(t, Render(m), 120, 40)
}

// TestJobRedactedTokenAbsent: the raw log holds a token; the source only has
// the redacted copy, so the token never reaches a frame.
func TestJobRedactedTokenAbsent(t *testing.T) {
	token := "tok-" + strings.Repeat("Q", 12)
	src := baseJobs()
	src.text[src.files[1].Path] = "start\n[REDACTED]\nend"
	m := openedJob(t, 120, 40, src)
	m, _ = press(m, "down")
	m, cmd := press(m, "enter")
	m = jrun(m, cmd)
	out := ansi.Strip(Render(m))
	if strings.Contains(out, token) || !strings.Contains(out, "[REDACTED]") {
		t.Errorf("frame:\n%s", out)
	}
	if len(src.calls) != 1 || !strings.HasPrefix(src.calls[0], ".ard/7/logs/") {
		t.Errorf("calls = %v", src.calls)
	}
}

func TestJobFileScroll(t *testing.T) {
	src := baseJobs()
	var b strings.Builder
	for i := 1; i <= 100; i++ {
		fmt.Fprintf(&b, "row %d\n", i)
	}
	src.text[".ard/7/worker-engineer.md"] = b.String()
	m := openedJob(t, 120, 24, src)
	m, cmd := press(m, "enter")
	m = jrun(m, cmd)
	top := ansi.Strip(Render(m))
	if !strings.Contains(top, "row 1") || !strings.Contains(top, "↓") {
		t.Fatalf("top:\n%s", top)
	}
	m, _ = press(m, "pgup")
	jobTop := func(m Model) int { return m.jobVP.top(m.jobSeqs(), fileRows(m.height)) }
	if jobTop(m) != 0 {
		t.Error("pgup must clamp at 0")
	}
	for i := 0; i < 50; i++ {
		m, _ = press(m, "pgdown")
	}
	if jobTop(m) != len(m.jobText)-fileRows(24) {
		t.Errorf("pgdn clamp: %d", jobTop(m))
	}
	if !strings.Contains(ansi.Strip(Render(m)), "row 100") {
		t.Error("bottom not shown")
	}
	// Short content: no scroll, no marker.
	m = openedJob(t, 120, 40, baseJobs())
	m, cmd = press(m, "enter")
	m = jrun(m, cmd)
	m, _ = press(m, "pgdown")
	if jobTop(m) != 0 || strings.Contains(ansi.Strip(Render(m)), "more") {
		t.Error("short content must not scroll")
	}
}

func TestJobPageSmall(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {minWidth, minHeight}} {
		m := openedJob(t, sz[0], sz[1], baseJobs())
		checkFrame(t, Render(m), sz[0], sz[1])
		m, cmd := press(m, "enter")
		m = jrun(m, cmd)
		checkFrame(t, Render(m), sz[0], sz[1])
	}
}

func TestJobPageGolden(t *testing.T) {
	nolog := baseJobs()
	nolog.files[1] = JobFile{Label: "log", Present: false}
	file := func(src *fakeJobs, w, h, sel int) Model {
		m := openedJob(t, w, h, src)
		for i := 0; i < sel; i++ {
			m, _ = press(m, "down")
		}
		m, cmd := press(m, "enter")
		return jrun(m, cmd)
	}
	cases := map[string]Model{
		"job-page-120x40":  openedJob(t, 120, 40, baseJobs()),
		"job-page-80x24":   openedJob(t, 80, 24, baseJobs()),
		"job-file-120x40":  file(baseJobs(), 120, 40, 0),
		"job-nolog-120x40": file(nolog, 120, 40, 1),
		"job-nolog-80x24":  openedJob(t, 80, 24, nolog),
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

func TestDetailLoadsIssueJobsOnOpenOnly(t *testing.T) {
	src := baseJobs()
	src.issueJobs = []IssueJob{{JobID: "a", Stage: "triage", Role: "lead", Status: "done", Attempt: 1}, {JobID: "b", Stage: "worker", Role: "engineer", Status: "running"}}
	m := model(120, 40, detailSnap()).WithJobs(src)
	m.view = 6
	m, cmd := m.loadDetailJobs()
	if cmd != nil || len(src.issueCalls) != 0 {
		t.Fatal("no detail open: nothing to load")
	}
	m.openDetail(2)
	m, cmd = m.loadDetailJobs()
	if cmd == nil {
		t.Fatal("opening the detail must start a load")
	}
	next, _ := m.Update(cmd())
	m = next.(Model)
	if len(src.issueCalls) != 1 || src.issueCalls[0] != 2 || len(m.detailJobs) != 2 {
		t.Fatalf("calls %v, jobs %d", src.issueCalls, len(m.detailJobs))
	}
	// a snapshot tick and another key on the same page load nothing more
	next, cmd = m.Update(snapMsg(m.snap))
	m = next.(Model)
	if cmd != nil {
		if _, ok := cmd().(tickMsg); !ok && len(src.issueCalls) != 1 {
			t.Error("snapshot tick loaded issue jobs")
		}
	}
	m, cmd = m.loadDetailJobs()
	if cmd != nil || len(src.issueCalls) != 1 {
		t.Errorf("repeat load: calls %v", src.issueCalls)
	}
	// a stale message for another issue is ignored
	next, _ = m.Update(issueJobsLoadedMsg{issue: 99, jobs: []IssueJob{{JobID: "z"}}})
	m = next.(Model)
	if len(m.detailJobs) != 2 {
		t.Errorf("stale message replaced the jobs: %+v", m.detailJobs)
	}
	// closing resets, so reopening loads again
	m.closeDetail()
	if m.detailJobs != nil {
		t.Error("closeDetail kept the jobs")
	}
}

func TestDetailIssueJobsErrorHeld(t *testing.T) {
	src := baseJobs()
	src.issueErr = errors.New("db down")
	m := model(120, 40, detailSnap()).WithJobs(src)
	m.openDetail(2)
	m, cmd := m.loadDetailJobs()
	next, _ := m.Update(cmd())
	m = next.(Model)
	if m.detailJobsErr != "db down" || m.detailJobs != nil {
		t.Errorf("err %q jobs %v", m.detailJobsErr, m.detailJobs)
	}
	_ = m.View()
}

func TestJobFileArrowsTopBottomAndIndicator(t *testing.T) {
	src := baseJobs()
	var b strings.Builder
	for i := 1; i <= 100; i++ {
		fmt.Fprintf(&b, "row %d\n", i)
	}
	src.text[".ard/7/worker-engineer.md"] = b.String()
	m := openedJob(t, 120, 24, src)
	m, cmd := press(m, "enter")
	m = jrun(m, cmd)
	top := func(m Model) int { return m.jobVP.top(m.jobSeqs(), fileRows(m.height)) }
	if !strings.Contains(ansi.Strip(Render(m)), "Autoscroll:Off") {
		t.Error("a file that does not grow shows autoscroll off")
	}
	m, _ = press(m, "down")
	m, _ = press(m, "down")
	if top(m) != 2 {
		t.Errorf("down x2: top %d", top(m))
	}
	m, _ = press(m, "up")
	if top(m) != 1 {
		t.Errorf("up: top %d", top(m))
	}
	m, _ = press(m, "G")
	if top(m) != len(m.jobText)-fileRows(24) {
		t.Errorf("G: top %d", top(m))
	}
	m, _ = press(m, "g")
	if top(m) != 0 {
		t.Errorf("g: top %d", top(m))
	}
	m, _ = press(m, "end")
	m, _ = press(m, "home")
	if top(m) != 0 {
		t.Errorf("home: top %d", top(m))
	}
	m, _ = press(m, "s")
	if !m.jobVP.off || !strings.Contains(ansi.Strip(Render(m)), "Autoscroll:Off") {
		t.Error("s must do nothing on a static file")
	}
}

func TestJobScrollByRemappedKeys(t *testing.T) {
	src := baseJobs()
	var b strings.Builder
	for i := 1; i <= 100; i++ {
		fmt.Fprintf(&b, "row %d\n", i)
	}
	src.text[".ard/7/worker-engineer.md"] = b.String()
	m := openedJob(t, 120, 24, src)
	m, cmd := press(m, "enter")
	m = jrun(m, cmd)
	// Move the log scroll actions off the arrow and page keys so the job
	// page's own actions handle them through jobScrollBy.
	m = remapped(t, m, map[keymap.Screen]map[string][]string{keymap.ScreenLog: {
		"scroll_down": {"ctrl+j"}, "scroll_up": {"ctrl+k"},
		"scroll_page_down": {"ctrl+n"}, "scroll_page_up": {"ctrl+p"},
	}})
	top := func(m Model) int { return m.jobVP.top(m.jobSeqs(), fileRows(m.height)) }
	page := fileRows(24) - 1
	m, _ = press(m, "down")
	m, _ = press(m, "down")
	if top(m) != 2 {
		t.Fatalf("down x2: %d", top(m))
	}
	m, _ = press(m, "up")
	if top(m) != 1 {
		t.Fatalf("up: %d", top(m))
	}
	m, _ = press(m, "pgdown")
	if top(m) != 1+page {
		t.Fatalf("pgdown: %d", top(m))
	}
	m, _ = press(m, "pgup")
	if top(m) != 1 {
		t.Fatalf("pgup: %d", top(m))
	}
	for i := 0; i < 3; i++ {
		m, _ = press(m, "up")
	}
	if top(m) != 0 {
		t.Errorf("clamp at top: %d", top(m))
	}
	for i := 0; i < 50; i++ {
		m, _ = press(m, "pgdown")
	}
	if want := len(m.jobText) - fileRows(24); top(m) != want {
		t.Errorf("clamp at bottom: %d want %d", top(m), want)
	}
	m.jobView = false
	before := m.jobVP
	m.jobScrollBy(5)
	if m.jobVP != before {
		t.Error("jobScrollBy scrolled outside the file view")
	}
}
