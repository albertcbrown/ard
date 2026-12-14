package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/snapshot"
)

type fakeAgentLog struct {
	res   AgentLogResult
	err   error
	calls []string
}

func (f *fakeAgentLog) AgentLog(_ context.Context, id string) (AgentLogResult, error) {
	f.calls = append(f.calls, id)
	return f.res, f.err
}

func ent(lines ...AgentLine) AgentEntry {
	var raw []string
	for _, l := range lines {
		raw = append(raw, fmt.Sprintf(`{"k":%q,"t":%q,"a":%q}`, l.Kind, l.Text, l.Tool+l.Arg))
	}
	return AgentEntry{Raw: strings.Join(raw, ""), Lines: lines}
}

// logModel is a view-3 model on issue 643 with a job of the given status and
// the Log tab open.
func logModel(w, h int, status string, src AgentLogSource) Model {
	s := mdSnap(true)
	t0 := s.TakenAt
	for i := range s.Open {
		if s.Open[i].Number == 643 {
			s.Open[i].Timeline = []snapshot.TimelineEntry{{JobID: "J1", Stage: "worker", Role: "engineer", Status: status, Attempt: 1, StartedAt: t0.Add(-time.Minute)}}
		}
	}
	s.Events = []snapshot.Event{
		{Time: t0.Add(-time.Minute), Msg: "claim", Attrs: "issue=643 role=engineer"},
		{Time: t0.Add(time.Minute), Msg: "close-out", Attrs: "issue=643 ok"},
	}
	m := model(w, h, s).WithAgentLog(src)
	for i, r := range m.rows() {
		if r.Number == 643 {
			m.selected = i
		}
	}
	m.tab = 3
	m.logMode = modeParsed // the existing tests cover the one-row view
	return m
}

// load runs one refresh tick and delivers the loaded message.
func load(t *testing.T, m Model) Model {
	t.Helper()
	cmd := m.logRefresh()
	if cmd == nil {
		return m
	}
	msg := cmd()
	m.onLogLoaded(msg.(logLoadedMsg))
	return m
}

func TestMergeOrder(t *testing.T) {
	t0 := time.Date(2026, 12, 9, 2, 0, 0, 0, time.UTC)
	events := []snapshot.Event{
		{Time: t0, Msg: "claim", Attrs: "issue=7"},
		{Time: t0.Add(10 * time.Second), Msg: "close-out", Attrs: "issue=7"},
		{Time: t0, Msg: "other", Attrs: "issue=8"},
	}
	entries := []logEntry{
		{ent(AgentLine{Kind: "thinking", Text: "a"}, AgentLine{Kind: "tool", Tool: "Read", Arg: "x"}), t0, 1},
		{ent(AgentLine{Kind: "result", Text: "ok"}), t0.Add(5 * time.Second), 2},
	}
	items := mergeLog(events, 7, entries, modeParsed, false)
	var got []string
	for _, it := range items {
		got = append(got, it.label)
	}
	want := "claim thinking tool result close-out"
	if strings.Join(got, " ") != want {
		t.Errorf("order = %v, want %s", got, want)
	}
	raw := mergeLog(nil, 7, entries, modeRaw, false)
	if len(raw) != 2 || raw[0].label != "raw" {
		t.Errorf("raw = %+v", raw)
	}
}

func TestFollowPauseResume(t *testing.T) {
	var es []AgentEntry
	for i := 0; i < 100; i++ {
		es = append(es, ent(AgentLine{Kind: "tool", Tool: "Read", Arg: fmt.Sprintf("file%03d", i)}))
	}
	src := &fakeAgentLog{res: AgentLogResult{State: LogRunning, Entries: es}}
	m := load(t, logModel(160, 45, "running", src))
	out := ansi.Strip(Render(m))
	if !strings.Contains(out, "Autoscroll:On") || !strings.Contains(out, "file099") || strings.Contains(out, "file000") {
		t.Fatalf("not following the end:\n%s", out)
	}
	m, _ = send(m, "up")
	out = ansi.Strip(Render(m))
	if !m.logVP.off || !strings.Contains(out, "Autoscroll:Off") {
		t.Fatalf("up did not pause:\n%s", out)
	}
	m, _ = send(m, "pgup")
	w, rows := m.logWidthRows()
	_, seqs := m.logAllLines(w)
	top := m.logVP.top(seqs, rows)
	// New output arrives while paused: the view stays put.
	es = append(es, ent(AgentLine{Kind: "tool", Tool: "Read", Arg: "file100"}))
	src.res.Entries = es
	m = load(t, m)
	_, seqs = m.logAllLines(w)
	if got := m.logVP.top(seqs, rows); got != top || !m.logVP.off {
		t.Errorf("paused view moved: %d -> %d", top, got)
	}
	m, _ = send(m, "G")
	out = ansi.Strip(Render(m))
	if m.logVP.off || !strings.Contains(out, "Autoscroll:On") || !strings.Contains(out, "file100") {
		t.Errorf("G did not resume:\n%s", out)
	}
	m, _ = send(m, "pgup", "pgdown", "pgdown", "pgdown", "pgdown", "pgdown", "pgdown")
	if !m.logVP.off {
		t.Error("scrolling back to the bottom must not resume autoscroll")
	}
	m, _ = send(m, "s")
	if m.logVP.off {
		t.Error("s must resume autoscroll")
	}
	m, _ = send(m, "s")
	if !m.logVP.off {
		t.Error("s must pause autoscroll")
	}
	m, _ = send(m, "G")
	if m, _ = send(m, "j"); m.logVP.off {
		t.Error("j must keep moving the issue list, not scroll")
	}
}

func TestRawToggle(t *testing.T) {
	e := ent(AgentLine{Kind: "text", Text: "hello world"})
	src := &fakeAgentLog{res: AgentLogResult{State: LogRunning, Entries: []AgentEntry{e}}}
	m := load(t, logModel(160, 45, "running", src))
	if out := ansi.Strip(Render(m)); !strings.Contains(out, "hello world") || !strings.Contains(out, "parsed") {
		t.Fatalf("parsed view:\n%s", out)
	}
	m, _ = send(m, "v")
	if out := ansi.Strip(Render(m)); !strings.Contains(out, `{"k":"text"`) || !strings.Contains(out, "raw") {
		t.Fatalf("raw view:\n%s", out)
	}
	m, _ = send(m, "v")
	if m.logMode != modeTranscript || !strings.Contains(ansi.Strip(Render(m)), "transcript") {
		t.Fatalf("mode after a full cycle = %v", m.logMode)
	}
}

func TestTrim(t *testing.T) {
	var es []AgentEntry
	for i := 0; i < logMaxEntries+50; i++ {
		es = append(es, AgentEntry{Raw: fmt.Sprintf("line%05d", i), Lines: []AgentLine{{Kind: "text", Text: fmt.Sprintf("t%05d", i)}}})
	}
	src := &fakeAgentLog{res: AgentLogResult{State: LogRunning, Entries: es}}
	m := load(t, logModel(160, 45, "running", src))
	if len(m.logEntries) != logMaxEntries || m.logEntries[len(m.logEntries)-1].Raw != fmt.Sprintf("line%05d", logMaxEntries+49) {
		t.Fatalf("held %d entries", len(m.logEntries))
	}
	if out := ansi.Strip(Render(m)); !strings.Contains(out, "t02049") {
		t.Errorf("newest line missing:\n%s", out)
	}
	m, _ = send(m, "pgup")
	big := strings.Repeat("x", 100<<10)
	m.logEntries = nil
	m.mergeTail([]AgentEntry{{Raw: big}, {Raw: big}, {Raw: big}})
	if len(m.logEntries) != 2 || !m.logTrimmed {
		t.Errorf("byte cap: %d entries, trimmed %v", len(m.logEntries), m.logTrimmed)
	}
	m.logVP = logViewport{}
	m.logEntries = []logEntry{{AgentEntry{Raw: "a", Lines: []AgentLine{{Kind: "text", Text: "a"}}}, time.Time{}, 1}}
	if out := ansi.Strip(Render(m)); !strings.Contains(out, "earlier output trimmed") {
		t.Errorf("no trimmed notice:\n%s", out)
	}
}

func TestTailWindowAppend(t *testing.T) {
	m := Model{now: func() time.Time { return time.Unix(0, 0) }}
	mk := func(names ...string) []AgentEntry {
		var out []AgentEntry
		for _, n := range names {
			out = append(out, AgentEntry{Raw: n})
		}
		return out
	}
	m.mergeTail(mk("a", "b", "c"))
	m.mergeTail(mk("b", "c", "d", "e"))
	var got []string
	for _, e := range m.logEntries {
		got = append(got, e.Raw)
	}
	if strings.Join(got, "") != "abcde" {
		t.Errorf("got %v", got)
	}
}

func TestWrap(t *testing.T) {
	long := strings.Repeat("word ", 60)
	src := &fakeAgentLog{res: AgentLogResult{State: LogRunning, Entries: []AgentEntry{
		ent(AgentLine{Kind: "thinking", Text: long}),
		ent(AgentLine{Kind: "tool", Tool: "Edit", Arg: strings.Repeat("p", 300)}),
	}}}
	m := load(t, logModel(160, 45, "running", src))
	out := ansi.Strip(Render(m))
	checkFrame(t, Render(m), 160, 45)
	if n := strings.Count(out, "word word"); n < 3 {
		t.Errorf("thinking did not wrap (%d lines):\n%s", n, out)
	}
	n := 0
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, "ppp") {
			n++
		}
	}
	if n != 1 {
		t.Errorf("tool line spans %d lines", n)
	}
}

func TestFinishedDropsRaw(t *testing.T) {
	src := &fakeAgentLog{res: AgentLogResult{State: LogRunning, Entries: []AgentEntry{ent(AgentLine{Kind: "text", Text: "RAWSECRET"})}}}
	m := load(t, logModel(160, 45, "running", src))
	if !strings.Contains(ansi.Strip(Render(m)), "RAWSECRET") {
		t.Fatal("running tail not shown")
	}
	// The job finishes but the source still answers from the tail.
	m = logModel(160, 45, "done", src)
	m.logKey, m.logEntries, m.logState = logKeyOf(643, "J1"), []logEntry{{ent(AgentLine{Kind: "text", Text: "RAWSECRET"}), time.Time{}, 1}}, LogRunning
	m = load(t, m)
	out := ansi.Strip(Render(m))
	if strings.Contains(out, "RAWSECRET") || len(m.logEntries) != 0 {
		t.Fatalf("raw content kept for a finished job:\n%s", out)
	}
	// Then the filtered copy arrives.
	src.res = AgentLogResult{State: LogRedacted, Entries: []AgentEntry{ent(AgentLine{Kind: "text", Text: "filtered text"})}}
	m = load(t, m)
	out = ansi.Strip(Render(m))
	if !strings.Contains(out, "filtered text") || !strings.Contains(out, "filtered log") || strings.Contains(out, "RAWSECRET") {
		t.Fatalf("filtered log:\n%s", out)
	}
	n := len(src.calls)
	if load(t, m); len(src.calls) != n {
		t.Error("a finished job's log is loaded once")
	}
}

func TestWithheldExpiredErrorAndEmpty(t *testing.T) {
	for _, st := range []string{LogWithheld, LogExpired, LogNone} {
		src := &fakeAgentLog{res: AgentLogResult{State: st, Note: "note-" + st}}
		m := load(t, logModel(160, 45, "done", src))
		if out := ansi.Strip(Render(m)); !strings.Contains(out, st+": note-"+st) || !strings.Contains(out, "claim") {
			t.Errorf("%s:\n%s", st, out)
		}
	}
	src := &fakeAgentLog{err: fmt.Errorf("boom\x1b[31m")}
	m := load(t, logModel(160, 45, "running", src))
	out := ansi.Strip(Render(m))
	if !strings.Contains(out, "agent log: boom") || strings.Contains(Render(m), "\x1b[31mboom") {
		t.Errorf("error line:\n%s", out)
	}
	src = &fakeAgentLog{res: AgentLogResult{State: LogRunning}}
	m = load(t, logModel(160, 45, "running", src))
	if out := ansi.Strip(Render(m)); !strings.Contains(out, "claim") || !strings.Contains(out, "live") {
		t.Errorf("empty tail:\n%s", out)
	}
}

func TestLogEventsOnlyWithoutSource(t *testing.T) {
	m := logModel(160, 45, "running", nil)
	m.agentLog = nil
	if out := ansi.Strip(Render(m)); !strings.Contains(out, "claim") {
		t.Errorf("events missing:\n%s", out)
	}
}

func TestLogGoldens(t *testing.T) {
	var es []AgentEntry
	es = append(es,
		ent(AgentLine{Kind: "thinking", Text: "The test failure is in fit(); the golden was recorded before the layout change, so the expected widths no longer match what the renderer produces."}),
		ent(AgentLine{Kind: "tool", Tool: "Read", Arg: "internal/ui/dashboard.go"}),
		ent(AgentLine{Kind: "result", Text: "package ui (120 lines)"}),
		ent(AgentLine{Kind: "text", Text: "I'll change scannerRow to take a layout."}),
		ent(AgentLine{Kind: "error", Text: "api retry: rate_limit"}),
	)
	for _, sz := range [][2]int{{120, 40}, {160, 45}} {
		name := fmt.Sprintf("view3-log-%dx%d", sz[0], sz[1])
		t.Run(name, func(t *testing.T) {
			src := &fakeAgentLog{res: AgentLogResult{State: LogRunning, Entries: es}}
			m := load(t, logModel(sz[0], sz[1], "running", src))
			out := Render(m)
			checkFrame(t, out, sz[0], sz[1])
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
