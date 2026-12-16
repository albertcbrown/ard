package ui

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/snapshot"
)

var update = flag.Bool("update", false, "rewrite golden files")

func TestClean(t *testing.T) {
	cases := map[string]string{
		"\x1b[31mred\x1b[0m": "red",
		"\x1b]0;pwn\x07x":    "x",
		"a\u009bb":           "ab",
		"a\rb\nc\td":         "a b c d",
		"a\x00b\x7fc":        "abc",
		"a\u202eb":           "ab",
		"a\xffb":             "ab",
		"héllo 🎉 日本":         "héllo 🎉 日本",
		"\x1bPq\x1b\\after":  "after",
	}
	for in, want := range cases {
		if got := Clean(in); got != want {
			t.Errorf("Clean(%q) = %q, want %q", in, got, want)
		}
	}
	if got := Trunc("日本語日本語", 5); ansi.StringWidth(got) > 5 {
		t.Errorf("Trunc too wide: %q", got)
	}
}

func fixed() snapshot.Snapshot {
	f := 1.25
	t0 := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	s := snapshot.Snapshot{
		TakenAt: t0,
		Pool:    snapshot.PoolView{Used: 2, Max: 4, Waiting: []snapshot.Waiting{{Class: "worker", Role: "engineer", Reason: snapshot.ReasonSlot, Count: 3, Oldest: 90 * time.Second}}},
		Running: []snapshot.RunningJob{{JobID: "j1", Issue: 414, PR: 628, Stage: "worker", Role: "engineer", Elapsed: 5 * time.Minute, Timeout: time.Hour, LiveCostUSD: &f}},
		Pause:   []snapshot.PauseView{{Loop: "workers", Reason: controller.ReasonLabel}},
		Ticks:   []snapshot.TickView{{Loop: "triage", Count: 7, End: t0, NextAt: t0.Add(3*time.Minute + 12*time.Second)}},
		Limits: snapshot.LimitsView{
			Windows: []snapshot.WindowView{{Window: "5h", Utilization: 0.42, Status: "allowed", ResetsAt: t0.Add(time.Hour)}},
			Blocks:  []snapshot.BlockView{{Family: "opus", Until: t0.Add(2 * time.Hour)}},
		},
		Spend:  snapshot.SpendView{RepoUSD: 3.5, RepoCap: 20},
		Events: []snapshot.Event{{Time: t0, Level: slog.LevelInfo, Msg: "serve.start", Attrs: "repo=o/r"}},
		Errors: []string{"state: boom"},
	}
	for i := 1; i <= 60; i++ {
		s.Issues = append(s.Issues, snapshot.IssueView{Issue: i, State: "triage:engineer done", Jobs: 1, CostUSD: &f})
	}
	return s
}

func model(w, h int, s snapshot.Snapshot) Model {
	// Fixtures describe a loaded mirror polled just now, unless a test says otherwise.
	s.IssuesLoaded = true
	if s.MirrorInterval == 0 {
		s.MirrorInterval = 30 * time.Second
	}
	if s.OpenAsOf.IsZero() {
		s.OpenAsOf = s.TakenAt
	}
	m := New("o/r", "/home/u/.ard/logs/o/r/serve.log", "v0.1.2", nil, nil)
	m.width, m.height, m.snap, m.sized, m.ascii = w, h, s, true, false
	taken := s.TakenAt
	m.now = func() time.Time { return taken }
	return m
}

// stress adds 500-character CJK/emoji titles and 2 KB event attributes.
func stress(s snapshot.Snapshot) snapshot.Snapshot {
	long := strings.Repeat("日本語🎉x", 100)
	s.Errors = []string{long}
	s.Events = nil
	for i := 0; i < 12; i++ {
		s.Events = append(s.Events, snapshot.Event{Time: s.TakenAt, Level: slog.LevelInfo, Msg: long, Attrs: strings.Repeat("k=v ", 512)})
	}
	s.Queue = []snapshot.QueueItem{{Issue: 2, Title: long, Role: "engineer", PlanURL: "https://github.com/o/r/blob/main/.ard/2/plan.md"}}
	return s
}

func TestGolden(t *testing.T) {
	sizes := [][2]int{{80, 24}, {120, 40}, {200, 60}, {18, 8}}
	for _, sz := range sizes {
		for _, mode := range []string{"", "-help", "-approve"} {
			name := fmt.Sprintf("%dx%d%s", sz[0], sz[1], mode)
			t.Run(name, func(t *testing.T) {
				w, h := sz[0], sz[1]
				m := model(w, h, stress(fixed())).WithApprove(func(int) (string, error) { return "", nil })
				switch mode {
				case "-help":
					m.help = true
				case "-approve":
					m.selected = 0
					m, _ = press(m, "a")
					if m.confirmApprove == nil {
						t.Fatal("confirm not open")
					}
				}
				out := Render(m)
				checkFrame(t, out, w, h)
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
	for _, name := range []string{"empty"} {
		out := Render(model(80, 24, snapshot.Snapshot{}))
		checkFrame(t, out, 80, 24)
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
	}
	bm, sm := model(200, 60, fixed()), model(80, 24, fixed())
	big, small := ansi.Strip(sharedBody(bm)), ansi.Strip(sharedBody(sm))
	if !strings.Contains(big, "Recent events") || strings.Contains(small, "Recent events") {
		t.Error("events panel must appear only on the large frame")
	}
}

// checkFrame asserts the frame invariants: h rows, each w cells, no \r.
func checkFrame(t *testing.T, out string, w, h int) {
	t.Helper()
	rows := strings.Split(out, "\n")
	if len(rows) != h {
		t.Errorf("%d rows, want %d", len(rows), h)
	}
	for _, l := range rows {
		if n := ansi.StringWidth(l); n != w {
			t.Errorf("row width %d, want %d: %q", n, w, l)
		}
		if strings.ContainsAny(l, "\r\n") {
			t.Errorf("row has a line break: %q", l)
		}
	}
}

func TestNoRenderBeforeSize(t *testing.T) {
	m := New("o/r", "", "dev", nil, nil)
	if got := Render(m); got != "" {
		t.Errorf("rendered before WindowSizeMsg: %q", got)
	}
}

func TestShrinkBlanksDroppedRows(t *testing.T) {
	s := fixed()
	s.Issues = s.Issues[:10]
	m := model(80, 40, s)
	before := strings.Split(ansi.Strip(sharedBody(m)), "\n")
	m.snap.Issues = s.Issues[:3]
	after := strings.Split(ansi.Strip(sharedBody(m)), "\n")
	if len(before) != len(after) {
		t.Fatal("height changed")
	}
	blank := strings.Repeat(" ", 80)
	n := 0
	for i := range before {
		if strings.HasPrefix(before[i], "#4 ") || strings.HasPrefix(before[i], "#10 ") {
			n++
			if after[i] != blank {
				t.Errorf("row %d not blank padding: %q", i, after[i])
			}
		}
	}
	if n != 2 {
		t.Fatalf("found %d dropped rows", n)
	}
}

func TestRunningHeading(t *testing.T) {
	for _, c := range []struct {
		p    snapshot.PoolView
		want string
	}{
		{snapshot.PoolView{Used: 2, Max: 3}, "Running 2/3"},
		{snapshot.PoolView{Used: 2, Max: 4, Override: true, ConfigMax: 3}, "Running 2/4 (config 3)"},
		{snapshot.PoolView{Used: 4, Max: 3}, "Running 4/3 draining"},
		{snapshot.PoolView{Used: 4, Max: 3, Override: true, ConfigMax: 5}, "Running 4/3 (config 5) draining"},
		{snapshot.PoolView{}, "Running -/-"},
	} {
		if got := runningHeading(c.p); got != c.want {
			t.Errorf("%+v: %q, want %q", c.p, got, c.want)
		}
	}
	out := ansi.Strip(Render(model(120, 40, fixed())))
	if strings.Contains(out, "pool ") || strings.Contains(out, "max_pods") {
		t.Errorf("old pool text still shown:\n%s", out)
	}
	if !strings.Contains(out, "Running 2/4") {
		t.Errorf("no Running heading:\n%s", out)
	}
}

func TestFrameBrandAndView(t *testing.T) {
	rows := strings.Split(ansi.Strip(Render(model(120, 24, fixed()))), "\n")
	if !strings.HasPrefix(rows[0], "Ard v0.1.2  ") {
		t.Errorf("brand/version missing: %q", rows[0])
	}
	if out := ansi.Strip(Render(model(99, 24, fixed()))); strings.Contains(out, "v0.1.2") || !strings.HasPrefix(out, "Ard  ") {
		t.Error("version must drop below 100 columns and Ard must stay")
	}
	for i := 1; i <= 5; i++ {
		m := model(100, 24, fixed())
		m.view = i
		if want := fmt.Sprintf("[%d %s]", i, viewNames[i-1]); !strings.Contains(Render(m), want) {
			t.Errorf("view label %s missing", want)
		}
	}
	m := model(100, 24, fixed())
	if !strings.Contains(Render(m), "[3 Master-detail]") {
		t.Error("default view is not 3")
	}
	m = model(120, 24, fixed())
	m.view = 7 // views 1-6 have their own footers
	for _, want := range []string{"1-6 views", "tab", "? help", "c config", "r redraw"} {
		if !strings.Contains(Render(m), want) {
			t.Errorf("hint %q missing", want)
		}
	}
}

func TestTinyAndHostileText(t *testing.T) {
	out := Render(model(18, 8, fixed()))
	checkFrame(t, out, 18, 8)
	if !strings.Contains(out, "terminal too small") {
		t.Error("no too-small message")
	}
	s := fixed()
	evil := "\x1b]0;pwn\x07a\nb\r日本語日本語日本語🎉"
	m := model(81, 24, s)
	m.Repo = evil
	m.toast = evil
	for w := 20; w < 40; w++ {
		m.width = w
		checkFrame(t, Render(m), w, 24)
	}
}

func TestEscapesInert(t *testing.T) {
	s := fixed()
	evil := "\x1b]0;pwn\x07\x1b[2J\x9b31m"
	s.Errors = []string{evil + "err"}
	s.Running[0].Role = evil + "role"
	s.Pause[0].Err = evil
	s.Events = []snapshot.Event{{Msg: evil + "msg", Attrs: evil}}
	s.Issues[0].State = evil + "state"
	for _, sz := range [][2]int{{80, 24}, {160, 50}} {
		out := Render(model(sz[0], sz[1], s))
		// Only SGR style sequences may remain.
		stripped := ansi.Strip(out)
		if strings.ContainsAny(stripped, "\x1b\x07\u009b") {
			t.Fatalf("control characters survived: %q", stripped)
		}
		if strings.Contains(out, "]0;pwn") || strings.Contains(out, "[2J") {
			t.Fatal("escape payload survived")
		}
	}
}

func key(s string) tea.Msg {
	switch s {
	case "ctrl+c":
		return tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "pgup":
		return tea.KeyPressMsg{Code: tea.KeyPgUp}
	case "pgdown":
		return tea.KeyPressMsg{Code: tea.KeyPgDown}
	case "end":
		return tea.KeyPressMsg{Code: tea.KeyEnd}
	}
	r := []rune(s)[0]
	return tea.KeyPressMsg{Code: r, Text: s}
}

func send(m Model, msgs ...string) (Model, tea.Cmd) {
	var cmd tea.Cmd
	for _, k := range msgs {
		var nm tea.Model
		nm, cmd = m.Update(key(k))
		m = nm.(Model)
	}
	return m, cmd
}

func isQuit(c tea.Cmd) bool {
	if c == nil {
		return false
	}
	_, ok := c().(tea.QuitMsg)
	return ok
}

func TestKeys(t *testing.T) {
	var opened []string
	m := model(80, 24, fixed())
	m.open = func(u string) error { opened = append(opened, u); return nil }

	m, _ = send(m, "k", "up")
	if m.selected != 0 {
		t.Errorf("selection below 0: %d", m.selected)
	}
	m, _ = send(m, "j", "down", "j")
	if m.selected != 3 {
		t.Errorf("selected = %d", m.selected)
	}
	m, _ = send(m, "o")
	if len(opened) != 1 || opened[0] != "https://github.com/o/r/issues/4" {
		t.Errorf("opened %v", opened)
	}
	for i := 0; i < 100; i++ {
		m, _ = send(m, "j")
	}
	if m.selected != 59 {
		t.Errorf("selection not clamped: %d", m.selected)
	}
	m, _ = send(m, "?")
	if !m.help {
		t.Error("? should show help")
	}
	m, _ = send(m, "?")
	if m.help {
		t.Error("? should hide help")
	}
	m, _ = send(m, "?")
	m, _ = press(m, "esc")
	if m.help {
		t.Error("esc should hide help")
	}
	m, c := send(m, "q")
	if !m.confirmQuit || isQuit(c) {
		t.Error("q must ask first")
	}
	m, c = send(m, "n")
	if m.confirmQuit || isQuit(c) {
		t.Error("n must cancel")
	}
	m, c = send(m, "q", "y")
	if !isQuit(c) {
		t.Error("q y must quit")
	}
	if _, c = send(model(80, 24, fixed()), "ctrl+c"); !isQuit(c) {
		t.Error("ctrl+c must quit at once")
	}
	empty := model(80, 24, snapshot.Snapshot{})
	empty.open = func(string) error { t.Error("open on empty list"); return nil }
	send(empty, "o", "j")
}

func TestUpdateTickAndResize(t *testing.T) {
	calls := 0
	m := New("o/r", "", "dev", func(context.Context) snapshot.Snapshot { calls++; return fixed() }, nil)
	nm, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	m = nm.(Model)
	if m.width != 120 || m.height != 30 {
		t.Fatalf("size %dx%d", m.width, m.height)
	}
	msg := m.Init()()
	if calls != 1 {
		t.Fatalf("take called %d times", calls)
	}
	nm, cmd := m.Update(msg)
	m = nm.(Model)
	if len(m.snap.Issues) != 60 || cmd == nil {
		t.Fatal("snapshot not stored or tick not scheduled")
	}
	nm, cmd = m.Update(tickMsg{})
	if cmd == nil {
		t.Fatal("tick must fetch")
	}
	cmd()
	if calls != 2 {
		t.Errorf("take called %d times", calls)
	}
	_ = fmt.Sprint(nm)
}

func keyMsg(s string) tea.KeyPressMsg {
	if s == "esc" {
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	}
	if s == "enter" {
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	}
	return tea.KeyPressMsg{Code: rune(s[0]), Text: s}
}

func press(m Model, s string) (Model, tea.Cmd) {
	n, cmd := m.Update(keyMsg(s))
	return n.(Model), cmd
}

func approveModel(calls *[]int) Model {
	s := fixed()
	s.Queue = []snapshot.QueueItem{{Issue: 2, Title: "Fix \x1b[31mthe\x1b[0m thing\nsecond line", Role: "engineer", PlanURL: "https://github.com/o/r/blob/main/.ard/2/plan.md"}}
	m := model(80, 24, s).WithApprove(func(n int) (string, error) {
		*calls = append(*calls, n)
		return fmt.Sprintf("approved #%d", n), nil
	})
	m.selected = 0 // issue #2, the only queued row
	return m
}

func TestApproveConfirmGolden(t *testing.T) {
	var calls []int
	m, _ := press(approveModel(&calls), "a")
	if m.confirmApprove == nil {
		t.Fatal("confirm screen not open")
	}
	got := ansi.Strip(Render(m)) + "\n"
	p := filepath.Join("testdata", "approve.golden")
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
	if strings.Contains(got, "\x1b") || strings.Contains(got, "second line\n") && !strings.Contains(got, "thing second line") {
		t.Errorf("title not sanitised:\n%s", got)
	}
}

func TestApproveYRunsOnce(t *testing.T) {
	var calls []int
	m, _ := press(approveModel(&calls), "a")
	m, cmd := press(m, "y")
	if m.confirmApprove != nil || cmd == nil {
		t.Fatal("y did not close the screen and run")
	}
	msg := cmd()
	n, _ := m.Update(msg)
	if len(calls) != 1 || calls[0] != 2 {
		t.Fatalf("calls = %v", calls)
	}
	if got := ansi.Strip(Render(n.(Model))); !strings.Contains(got, "approved #2") {
		t.Errorf("no result line:\n%s", got)
	}
}

func TestApproveErrorShown(t *testing.T) {
	m := approveModel(new([]int)).WithApprove(func(int) (string, error) { return "", fmt.Errorf("boom") })
	m, _ = press(m, "a")
	m, cmd := press(m, "y")
	n, _ := m.Update(cmd())
	if got := ansi.Strip(Render(n.(Model))); !strings.Contains(got, "failed: boom") {
		t.Errorf("no error line:\n%s", got)
	}
}

func TestApproveCancelKeys(t *testing.T) {
	for _, k := range []string{"esc", "enter", "n", "x", "a"} {
		var calls []int
		m, _ := press(approveModel(&calls), "a")
		m, cmd := press(m, k)
		if cmd != nil || m.confirmApprove != nil || len(calls) != 0 {
			t.Errorf("key %q: cmd=%v open=%v calls=%v", k, cmd != nil, m.confirmApprove != nil, calls)
		}
	}
}

func TestApproveIgnoredOffQueue(t *testing.T) {
	var calls []int
	m := approveModel(&calls)
	m.selected = 1 // #1 is not in the queue (#2 is row 0)
	m, _ = press(m, "a")
	if m.confirmApprove != nil {
		t.Error("opened on a non-queue row")
	}
	e := model(80, 24, snapshot.Snapshot{}).WithApprove(func(int) (string, error) { return "", nil })
	if e, _ = press(e, "a"); e.confirmApprove != nil {
		t.Error("opened on an empty list")
	}
	if len(calls) != 0 {
		t.Errorf("calls = %v", calls)
	}
}

func TestViewAndRedrawKeys(t *testing.T) {
	m := model(80, 24, fixed())
	if m.view != 3 {
		t.Fatalf("default view %d", m.view)
	}
	for _, k := range []string{"1", "2", "3", "4", "5", "6"} {
		m, _ = send(m, k)
		if want := int(k[0] - '0'); m.view != want {
			t.Errorf("%s: view %d", k, m.view)
		}
	}
	m.view = 3
	for _, want := range []int{4, 5, 6, 1} {
		m, _ = press2(m, tea.KeyPressMsg{Code: tea.KeyTab})
		if m.view != want {
			t.Errorf("tab: view %d, want %d", m.view, want)
		}
	}
	m.view = 3
	for _, want := range []int{2, 1, 6, 5} {
		m, _ = press2(m, tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
		if m.view != want {
			t.Errorf("shift+tab: view %d, want %d", m.view, want)
		}
	}
	for _, k := range []tea.KeyPressMsg{{Code: 'r', Text: "r"}, {Code: 'l', Mod: tea.ModCtrl}} {
		var calls []int
		a := approveModel(&calls)
		a, _ = press(a, "a")
		a.selected = 1
		before := a
		a, cmd := press2(a, k)
		if cmd == nil || a.selected != before.selected || a.confirmApprove == nil {
			t.Errorf("%v: cmd=%v selected=%d confirm=%v", k, cmd != nil, a.selected, a.confirmApprove != nil)
		}
		q := model(80, 24, fixed())
		q.confirmQuit = true
		if q, cmd = press2(q, k); cmd == nil || !q.confirmQuit {
			t.Errorf("%v cancelled the quit confirm", k)
		}
		u := model(80, 24, fixed())
		u.confirmUnpause = true
		if u, cmd = press2(u, k); cmd == nil || !u.confirmUnpause {
			t.Errorf("%v cancelled the unpause confirm", k)
		}
		h := model(80, 24, fixed())
		h.help = true
		if h, cmd = press2(h, k); cmd == nil || !h.help {
			t.Errorf("%v closed help", k)
		}
	}
}

func press2(m Model, k tea.KeyPressMsg) (Model, tea.Cmd) {
	n, c := m.Update(k)
	return n.(Model), c
}

func TestHelpCloseRestoresScreen(t *testing.T) {
	m := model(100, 30, fixed())
	m.selected = 5
	before := Render(m)
	h, _ := press(m, "?")
	if h.view != 3 || !strings.Contains(ansi.Strip(Render(h)), "Help · ard serve command center") {
		t.Fatal("help not shown")
	}
	h, _ = press(h, "j") // ignored while help is open
	if h.selected != 5 {
		t.Error("keys must be ignored in help")
	}
	h, _ = press(h, "esc")
	if Render(h) != before {
		t.Error("screen differs after closing help")
	}
}

func TestResizeClears(t *testing.T) {
	m := New("o/r", "", "dev", nil, nil)
	nm, cmd := m.Update(tea.WindowSizeMsg{Width: 90, Height: 30})
	if cmd == nil || !nm.(Model).sized {
		t.Error("resize must clear the screen and mark the model sized")
	}
}

func TestCountdown(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		name            string
		tv              snapshot.TickView
		running, paused bool
		want            string
	}{
		{"running", snapshot.TickView{NextAt: now.Add(time.Minute)}, true, false, "running"},
		{"overrun", snapshot.TickView{Overrun: 45 * time.Second}, true, false, "overrun 45s"},
		{"paused", snapshot.TickView{NextAt: now.Add(time.Minute)}, false, true, "paused"},
		{"past", snapshot.TickView{NextAt: now.Add(-time.Second)}, false, false, "now"},
		{"zero", snapshot.TickView{}, false, false, "now"},
		{"in", snapshot.TickView{NextAt: now.Add(3*time.Minute + 12*time.Second)}, false, false, "in 3:12"},
		{"backoff", snapshot.TickView{NextAt: now.Add(9 * time.Minute), Backoff: true}, false, false, "backoff 9m"},
	} {
		if got := countdown(c.tv, c.running, c.paused, now); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// sharedBody renders the shared body as Render frames it. No view shows it
// any more (views 1-5 each have their own body); it remains behind the
// approval prompt, so its content is tested through this helper.
func sharedBody(m Model) string {
	h := m.height - 3
	lines := renderBody(m, h)
	if len(lines) > h {
		lines = lines[:h]
	}
	for len(lines) < h {
		lines = append(lines, "")
	}
	for i := range lines {
		lines[i] = fit(lines[i], m.width)
	}
	return strings.Join(lines, "\n")
}

func TestHeaderViewNames(t *testing.T) {
	want := []string{"[1 Dashboard]", "[2 Agents]", "[3 Master-detail]", "[4 Timeline]", "[5 Calm]", "[6 Issue list]"}
	for _, sz := range [][2]int{{80, 24}, {120, 40}, {160, 45}} {
		for i, label := range want {
			m := model(sz[0], sz[1], fixed())
			m.view = i + 1
			if out := ansi.Strip(Render(m)); !strings.Contains(out, label) {
				t.Errorf("%dx%d view %d: %s missing", sz[0], sz[1], i+1, label)
			}
		}
	}
}

func TestHelpNamesViews(t *testing.T) {
	m := model(120, 40, fixed())
	m.view, m.help = 7, true // no page help: the shared text
	if out := ansi.Strip(Render(m)); !strings.Contains(out, "2 Agents") {
		t.Errorf("help does not name view 2:\n%s", out)
	}
}
