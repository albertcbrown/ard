package ui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

type fakeScanners struct {
	facts  ScannerFacts
	runs   []ScannerRunRow
	issues []ScannerIssueRow
	logs   map[string]LogResult
	err    error
}

func (f *fakeScanners) Scanner(_ context.Context, name string) (ScannerFacts, []ScannerRunRow, []ScannerIssueRow, error) {
	return f.facts, f.runs, f.issues, f.err
}

func (f *fakeScanners) RunLog(_ context.Context, _, key string) (LogResult, error) {
	r, ok := f.logs[key]
	if !ok {
		return LogResult{}, errors.New("unknown run")
	}
	return r, nil
}

func baseScanners() *fakeScanners {
	t0 := time.Date(2026, 12, 10, 4, 0, 0, 0, time.UTC)
	c := 0.25
	return &fakeScanners{
		facts: ScannerFacts{Name: "cve", LastOutcome: "ok", LastSHA: "abcdef1234567890", Spend24h: &c, Spend7d: &c, Spend30d: &c},
		runs: []ScannerRunRow{
			{Key: "J2", Start: t0.Add(time.Hour), Outcome: "running", Running: true},
			{Key: "J1", Start: t0, End: t0.Add(time.Minute), Outcome: "ok", SHA: "abcdef1234567890", Found: 2, Filed: 1, CostUSD: &c},
			{Key: "run-3", Start: t0.Add(-time.Hour), End: t0.Add(-time.Hour), Outcome: "scan_failed"},
		},
		issues: []ScannerIssueRow{{Issue: 12, Title: "bad \x1b[31mtitle", Open: true, Findings: 2}},
		logs: map[string]LogResult{
			"J1": {State: LogRedacted, Content: "line one\nline \x1b[31mtwo\x07\nline three\n"},
			"J2": {State: LogRunning, Content: "live tail line\n"},
		},
	}
}

func scModel(t *testing.T, src ScannerSource) Model {
	t.Helper()
	var calls []runCall
	m := runNowModel(t, 120, 40, "cve", &calls).WithScanners(src)
	return m
}

func scRun(m Model, cmd tea.Cmd) Model {
	for cmd != nil {
		msg := cmd()
		var next tea.Model
		next, cmd = m.Update(msg)
		m = next.(Model)
		switch msg.(type) {
		case scannerLoadedMsg, runLogLoadedMsg:
		default:
			return m
		}
	}
	return m
}

func openedScanner(t *testing.T, src ScannerSource) Model {
	t.Helper()
	m, cmd := press(scModel(t, src), "enter")
	if !m.scPage || cmd == nil {
		t.Fatal("enter did not open the scanner page")
	}
	return scRun(m, cmd)
}

func TestScannerPageFacts(t *testing.T) {
	out := ansi.Strip(Render(openedScanner(t, baseScanners())))
	for _, want := range []string{"scanner cve", "ok · abcdef123456", "24h $0.25", "running", "scan_failed", "found 2 filed 1", "#12", "open"} {
		if !strings.Contains(out, want) {
			t.Errorf("frame lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "\x1b") || strings.Contains(out, "[31m") {
		t.Errorf("control sequence reached the frame:\n%s", out)
	}
	// Schedule comes from the snapshot.
	if !strings.Contains(out, "Every     6h00m") {
		t.Errorf("no schedule:\n%s", out)
	}
}

func TestScannerPageNoSource(t *testing.T) {
	var calls []runCall
	m := runNowModel(t, 120, 40, "cve", &calls)
	m, cmd := press(m, "enter")
	if m.scPage || cmd != nil || m.toast == "" {
		t.Errorf("page=%v cmd=%v toast=%q", m.scPage, cmd != nil, m.toast)
	}
}

func TestScannerLoopRowStillToasts(t *testing.T) {
	var calls []runCall
	m := runNowModel(t, 120, 40, "scanners", &calls).WithScanners(baseScanners())
	m, cmd := press(m, "enter")
	if m.scPage || cmd != nil || m.toast != "nothing to open here" {
		t.Errorf("page=%v toast=%q", m.scPage, m.toast)
	}
}

func TestScannerEnterEscRestoresFocus(t *testing.T) {
	m0 := scModel(t, baseScanners())
	sel := m0.boxSel[boxTick]
	m := openedScanner(t, baseScanners())
	m, _ = press(m, "esc")
	if m.scPage || m.focus != boxTick || m.boxSel[boxTick] != sel || len(m.dashNav) != 0 {
		t.Errorf("page=%v focus=%v sel=%d nav=%d", m.scPage, m.focus, m.boxSel[boxTick], len(m.dashNav))
	}
}

func TestScannerLogView(t *testing.T) {
	m := openedScanner(t, baseScanners())
	m, _ = press(m, "j") // J1
	m, cmd := press(m, "enter")
	m = scRun(m, cmd)
	out := ansi.Strip(Render(m))
	if !m.scLog || !strings.Contains(out, "line two") || !strings.Contains(out, "(redacted)") || strings.Contains(out, "\x07") {
		t.Fatalf("log view:\n%s", out)
	}
	m, _ = press(m, "esc")
	if m.scLog || !m.scPage {
		t.Error("esc from the log must return to the page")
	}
}

func TestScannerLogStates(t *testing.T) {
	for _, c := range []struct {
		res  LogResult
		want string
	}{
		{LogResult{State: LogWithheld, Note: "not redacted"}, "withheld: not redacted"},
		{LogResult{State: LogExpired}, "log expired (7-day retention)"},
		{LogResult{State: LogNone}, "no log for this run"},
		{LogResult{State: LogRunning, Content: "tail text"}, "live tail"},
	} {
		src := baseScanners()
		src.logs["J2"] = c.res
		m, cmd := press(openedScanner(t, src), "enter") // the running run on top
		out := ansi.Strip(Render(scRun(m, cmd)))
		if !strings.Contains(out, c.want) {
			t.Errorf("%s: frame lacks %q:\n%s", c.res.State, c.want, out)
		}
	}
}

func TestScannerLogErrorAndLarge(t *testing.T) {
	src := baseScanners()
	src.logs["J1"] = LogResult{State: LogRedacted, Content: strings.Repeat("x", maxLogContent+1)}
	m, _ := press(openedScanner(t, src), "j")
	m, cmd := press(m, "enter")
	if out := ansi.Strip(Render(scRun(m, cmd))); !strings.Contains(out, "larger than 1 MiB") {
		t.Errorf("large log:\n%s", out)
	}
	delete(src.logs, "J2") // the source now fails for the running run
	m2, cmd := press(openedScanner(t, src), "enter")
	if out := ansi.Strip(Render(scRun(m2, cmd))); !strings.Contains(out, "cannot read log") {
		t.Errorf("error:\n%s", out)
	}
}

func TestScannerRunningToFinishedDropsTail(t *testing.T) {
	src := baseScanners()
	m, cmd := press(openedScanner(t, src), "enter")
	m = scRun(m, cmd)
	if !strings.Contains(ansi.Strip(Render(m)), "live tail line") {
		t.Fatal("tail not shown")
	}
	// The run ends: the list no longer says running, and a late tail reply arrives.
	src.runs[0].Running, src.runs[0].Outcome = false, "ok"
	m = scRun(m, m.loadScanner())
	n, _ := m.Update(runLogLoadedMsg{name: "cve", key: "J2", res: LogResult{State: LogRunning, Content: "live tail line\n"}})
	out := ansi.Strip(Render(n.(Model)))
	if strings.Contains(out, "live tail line") {
		t.Errorf("tail content stayed on screen for a finished run:\n%s", out)
	}
}

func TestScannerSelectionStableAcrossRefresh(t *testing.T) {
	src := baseScanners()
	m, _ := press(openedScanner(t, src), "j") // J1
	t0 := src.runs[0].Start
	src.runs = append([]ScannerRunRow{{Key: "J9", Start: t0.Add(time.Hour), Outcome: "running", Running: true}}, src.runs...)
	m = scRun(m, m.loadScanner())
	if m.scSelKey != "J1" || m.scRuns[m.scSel].Key != "J1" {
		t.Errorf("selection moved to %d (%s)", m.scSel, m.scSelKey)
	}
}

func TestScannerScrollClampAndFollow(t *testing.T) {
	src := baseScanners()
	var b strings.Builder
	for i := 0; i < 100; i++ {
		b.WriteString("row\n")
	}
	src.logs["J2"] = LogResult{State: LogRunning, Content: b.String()}
	m, cmd := press(openedScanner(t, src), "enter")
	m = scRun(m, cmd)
	top := len(m.scLogText) - fileRows(m.height)
	scTop := func(m Model) int { _, s := m.scLines(); return m.scVP.top(s, fileRows(m.height)) }
	if m.scVP.off || scTop(m) != top {
		t.Fatalf("off=%v scroll=%d want %d", m.scVP.off, scTop(m), top)
	}
	m, _ = press(m, "pgup")
	if !m.scVP.off || scTop(m) != top-(fileRows(m.height)-1) {
		t.Errorf("after pgup off=%v scroll=%d", m.scVP.off, scTop(m))
	}
	for i := 0; i < 20; i++ {
		m, _ = press(m, "pgdown")
	}
	if scTop(m) != top || !m.scVP.off {
		t.Errorf("pgdown clamp scroll=%d off=%v", scTop(m), m.scVP.off)
	}
	for i := 0; i < 20; i++ {
		m, _ = press(m, "pgup")
	}
	if scTop(m) != 0 {
		t.Errorf("pgup clamp scroll=%d", scTop(m))
	}
}

func TestScannerLoadError(t *testing.T) {
	src := baseScanners()
	src.err = errors.New("db gone")
	out := ansi.Strip(Render(openedScanner(t, src)))
	if !strings.Contains(out, "cannot load scanner: db gone") {
		t.Errorf("error frame:\n%s", out)
	}
}

func TestScannerFooter(t *testing.T) {
	var calls []runCall
	m := runNowModel(t, 120, 40, "cve", &calls).WithScanners(baseScanners())
	if f := m.footer(); !strings.Contains(f, "enter open  n run now") {
		t.Errorf("scanner row footer %q", f)
	}
	m = runNowModel(t, 120, 40, "scanners", &calls).WithScanners(baseScanners())
	if f := m.footer(); strings.Contains(f, "enter open") {
		t.Errorf("loop row footer %q", f)
	}
}

func TestScannerGoldens(t *testing.T) {
	for _, sz := range [][2]int{{120, 40}, {80, 24}} {
		m := openedScanner(t, baseScanners())
		m.width, m.height = sz[0], sz[1]
		goldenFile(t, fmt.Sprintf("scanner-page-%dx%d", sz[0], sz[1]), Render(m))
	}
	m, _ := press(openedScanner(t, baseScanners()), "j")
	m, cmd := press(m, "enter")
	goldenFile(t, "scanner-log-redacted", Render(scRun(m, cmd)))
	src := baseScanners()
	src.logs["J1"] = LogResult{State: LogWithheld, Note: "not redacted"}
	m, _ = press(openedScanner(t, src), "j")
	m, cmd = press(m, "enter")
	goldenFile(t, "scanner-log-withheld", Render(scRun(m, cmd)))
}

func TestScannerAutoscrollAnchoredAcrossTailReplacement(t *testing.T) {
	src := baseScanners()
	mk := func(from, to int) string {
		var b strings.Builder
		for i := from; i < to; i++ {
			fmt.Fprintf(&b, "line %03d\n", i)
		}
		return b.String()
	}
	src.logs["J2"] = LogResult{State: LogRunning, Content: mk(0, 100)}
	m, cmd := press(openedScanner(t, src), "enter")
	m = scRun(m, cmd)
	deliver := func(m Model, text string) Model {
		m.onRunLogLoaded(runLogLoadedMsg{name: m.scName, key: m.scSelKey, res: LogResult{State: LogRunning, Content: text}})
		return m
	}
	topLine := func(m Model) string {
		lines, seqs := m.scLines()
		return lines[m.scVP.top(seqs, fileRows(m.height))]
	}
	if !strings.Contains(ansi.Strip(Render(m)), "Autoscroll:On") {
		t.Fatal("indicator missing")
	}
	m, _ = press(m, "g")
	m, _ = press(m, "down")
	m, _ = press(m, "down")
	m, _ = press(m, "down")
	want := topLine(m)
	if want != "line 003" {
		t.Fatalf("top = %q", want)
	}
	// The tail window moves on by two lines and grows: the anchor line stays on top.
	m = deliver(m, mk(1, 110))
	if got := topLine(m); got != want || !m.scVP.off {
		t.Errorf("top = %q, want %q", got, want)
	}
	// The anchored line leaves the window: the view clamps to the start.
	m = deliver(m, mk(50, 160))
	if got := topLine(m); got != "line 050" {
		t.Errorf("clamped top = %q", got)
	}
	// s resumes and the view sticks to the end.
	m, _ = press(m, "s")
	m = deliver(m, mk(60, 200))
	if got := topLine(m); got != fmt.Sprintf("line %03d", 200-fileRows(m.height)) {
		t.Errorf("following top = %q", got)
	}
	m, _ = press(m, "g")
	if topLine(m) != "line 060" {
		t.Error("g must go to the top")
	}
	m, _ = press(m, "G")
	if m.scVP.off {
		t.Error("G must resume autoscroll")
	}
}

// scRunNowModel is the scanner page with a fake run-now function that records its calls.
func scRunNowModel(t *testing.T, calls *[]string, err error) Model {
	m := openedScanner(t, baseScanners())
	m.runNow = func(kind, name string) (string, error) {
		*calls = append(*calls, kind+":"+name)
		if err != nil {
			return "", err
		}
		return "scanner " + name + " queued; runs on the next scanners tick", nil
	}
	return m
}

func runCmdMsgs(m Model, cmd tea.Cmd) Model {
	if cmd == nil {
		return m
	}
	n, _ := m.Update(cmd())
	return n.(Model)
}

func TestScannerRunNow(t *testing.T) {
	var calls []string
	m := scRunNowModel(t, &calls, nil)
	m, _ = press(m, "n")
	if m.confirmRunNow == nil || m.confirmRunNow.Name != m.scName {
		t.Fatal("no prompt")
	}
	if !strings.Contains(ansi.Strip(Render(m)), "Run scanner "+m.scName+" now? [y/N]") {
		t.Fatal("prompt not drawn")
	}
	m, cmd := press(m, "y")
	if cmd == nil {
		t.Fatal("no command")
	}
	m = runCmdMsgs(m, cmd)
	if len(calls) != 1 || calls[0] != "scanner:"+m.scName {
		t.Fatalf("calls %v", calls)
	}
	if !strings.Contains(m.toast, "queued; runs on the next scanners tick") && !strings.Contains(m.toast, "is running") {
		t.Fatalf("toast %q", m.toast)
	}
	if !strings.Contains(ansi.Strip(Render(m)), m.toast) {
		t.Fatal("toast not drawn")
	}
}

func TestScannerRunNowCancelAndGuards(t *testing.T) {
	for _, k := range []string{"N", "esc", "x"} {
		var calls []string
		m, _ := press(scRunNowModel(t, &calls, nil), "n")
		m, cmd := press(m, k)
		if cmd != nil || m.confirmRunNow != nil || len(calls) != 0 {
			t.Errorf("key %q did not cancel", k)
		}
	}
	var calls []string
	m := scRunNowModel(t, &calls, nil)
	m.scLog = true
	if m, _ = press(m, "n"); m.confirmRunNow != nil {
		t.Error("n in the log view asked")
	}
	m = scRunNowModel(t, &calls, nil)
	m.runNow = nil
	if m, _ = press(m, "n"); m.confirmRunNow != nil {
		t.Error("n without runNow asked")
	}
}

func TestScannerRunNowToasts(t *testing.T) {
	var calls []string
	m := scRunNowModel(t, &calls, fmt.Errorf("boom"))
	m, _ = press(m, "n")
	m, cmd := press(m, "y")
	m = runCmdMsgs(m, cmd)
	if want := "run scanner " + m.scName + " failed: boom"; m.toast != want {
		t.Errorf("toast %q", m.toast)
	}
	m = scRunNowModel(t, &calls, nil)
	m.scRuns = append([]ScannerRunRow{{Key: "run", Running: true}}, m.scRuns...)
	m, _ = press(m, "n")
	m, cmd = press(m, "y")
	m = runCmdMsgs(m, cmd)
	if want := m.scName + " is running; runs again when it ends"; m.toast != want {
		t.Errorf("toast %q", m.toast)
	}
	for _, sz := range [][2]int{{80, 24}, {120, 40}} {
		for _, log := range []bool{false, true} {
			m.width, m.height, m.scLog = sz[0], sz[1], log
			rows := strings.Split(ansi.Strip(Render(m)), "\n")
			if !strings.Contains(rows[len(rows)-1], "is running; runs again when it ends") {
				t.Errorf("%dx%d log=%v: toast not on the last row", sz[0], sz[1], log)
			}
		}
	}
}

func TestScannerRunNowGoldens(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {120, 40}} {
		var calls []string
		size := func(m Model, log bool) Model { m.width, m.height, m.scLog = sz[0], sz[1], log; return m }
		name := func(s string) string { return fmt.Sprintf("scanner-runnow-%s-%dx%d", s, sz[0], sz[1]) }
		m, _ := press(scRunNowModel(t, &calls, nil), "n")
		goldenFile(t, name("prompt"), Render(size(m, false)))
		m, cmd := press(m, "y")
		ok := runCmdMsgs(m, cmd)
		goldenFile(t, name("queued"), Render(size(ok, false)))
		goldenFile(t, name("queued-log"), Render(size(ok, true)))
		f, _ := press(scRunNowModel(t, &calls, errors.New("boom")), "n")
		f, cmd = press(f, "y")
		goldenFile(t, name("failed"), Render(size(runCmdMsgs(f, cmd), false)))
		b := scRunNowModel(t, &calls, nil)
		b.scRuns = append([]ScannerRunRow{{Key: "run", Running: true}}, b.scRuns...)
		b, _ = press(b, "n")
		b, cmd = press(b, "y")
		goldenFile(t, name("running"), Render(size(runCmdMsgs(b, cmd), true)))
	}
}

func TestScannerPageFailingFacts(t *testing.T) {
	ok := time.Now().Add(-3 * time.Hour)
	for _, c := range []struct {
		name  string
		facts ScannerFacts
		want  []string
	}{
		{"failing", ScannerFacts{Failing: 3, LastOK: ok, LastError: "prepare scan: exit status 1"},
			[]string{"error · 3 consecutive failures", "Last ok", "Error     prepare scan: exit status 1"}},
		{"never succeeded", ScannerFacts{Failing: 2, LastError: "boom"}, []string{"2 consecutive failures", "never succeeded"}},
		{"hostile error", ScannerFacts{Failing: 2, LastError: "bad \x1b[31mred\x07\nsecond"}, []string{"Error     bad "}},
		{"failed log", ScannerFacts{LastFailLog: "scanner-cve-1.log", LastFailTail: []string{"boom \x1b[31mred", "last"}},
			[]string{"Log       scanner-cve-1.log", "Tail      boom ", "Tail      last"}},
		{"healthy", ScannerFacts{LastOK: ok}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			src := baseScanners()
			f := src.facts
			f.Failing, f.LastOK, f.LastError = c.facts.Failing, c.facts.LastOK, c.facts.LastError
			f.LastFailLog, f.LastFailTail = c.facts.LastFailLog, c.facts.LastFailTail
			src.facts = f
			out := ansi.Strip(Render(openedScanner(t, src)))
			for _, w := range c.want {
				if !strings.Contains(out, w) {
					t.Errorf("frame lacks %q:\n%s", w, out)
				}
			}
			if c.want == nil && (strings.Contains(out, "consecutive") || strings.Contains(out, "Last ok")) {
				t.Errorf("healthy scanner shows failure lines:\n%s", out)
			}
			if strings.Contains(out, "\x1b") || strings.Contains(out, "\x07") {
				t.Errorf("hostile text reached the frame:\n%s", out)
			}
		})
	}
}

func heldScanners() *fakeScanners {
	src := baseScanners()
	t0 := time.Date(2026, 12, 14, 21, 0, 0, 0, time.UTC)
	src.facts.LastOutcome = "dropped_backpressure"
	src.facts.MaxOpen, src.facts.Open, src.facts.OpenFindings = 5, 5, 9
	src.facts.Created7d, src.facts.Created30d = 4, 11
	src.facts.HeldRuns, src.facts.HeldSince = 3, t0
	seven := 7
	src.facts.Backlog, src.facts.BacklogAt = &seven, t0.Add(-6*time.Hour)
	src.runs = []ScannerRunRow{
		{Key: "run-9", Start: t0.Add(2 * time.Hour), Outcome: "dropped_backpressure"},
		{Key: "run-8", Start: t0.Add(time.Hour), Outcome: "dropped_backpressure"},
		{Key: "run-7", Start: t0, Outcome: "dropped_backpressure"},
		{Key: "J1", Start: t0.Add(-6 * time.Hour), End: t0.Add(-6*time.Hour + time.Minute), Outcome: "ok", Found: 12, Filed: 5, Held: 7},
	}
	return src
}

func TestScannerFactLinesHeld(t *testing.T) {
	zero := 0
	for _, tt := range []struct {
		name  string
		mod   func(f *ScannerFacts)
		want  []string
		avoid []string
	}{
		{"held at max_open", func(f *ScannerFacts) {}, []string{
			"Held      at max_open since 2026-12-14", "3 runs skipped · open 5/5",
			"Filed     created 4 issues in 7d, 11 in 30d · 5 open now (9 open findings)",
			"Backlog   7 findings found but not filed · from scan 2026-12-14"}, nil},
		{"one run", func(f *ScannerFacts) { f.HeldRuns = 1 }, []string{"1 run skipped"}, []string{"1 runs"}},
		{"global cap", func(f *ScannerFacts) { f.GlobalCap, f.GlobalOpen, f.GlobalMax = true, 30, 30 },
			[]string{"at global_max_open since", "open 30/30 across scanners"}, []string{"at max_open"}},
		{"not held", func(f *ScannerFacts) { f.HeldRuns = 0 }, []string{"Filed     created"}, []string{"Held "}},
		{"backlog none", func(f *ScannerFacts) { f.Backlog = &zero }, []string{"Backlog   none · from scan"}, nil},
		{"backlog unknown", func(f *ScannerFacts) { f.Backlog = nil }, []string{"Backlog   unknown · no scan recorded since upgrade"}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := heldScanners().facts
			tt.mod(&f)
			var b strings.Builder
			for _, l := range scannerHeldLines(&f) {
				b.WriteString(l + "\n")
			}
			out := b.String()
			for _, w := range tt.want {
				if !strings.Contains(out, w) {
					t.Errorf("lacks %q:\n%s", w, out)
				}
			}
			for _, w := range tt.avoid {
				if strings.Contains(out, w) {
					t.Errorf("has %q:\n%s", w, out)
				}
			}
		})
	}
}

func TestScannerHeldGoldens(t *testing.T) {
	for _, sz := range [][2]int{{120, 40}, {80, 24}} {
		m := openedScanner(t, heldScanners())
		m.width, m.height = sz[0], sz[1]
		out := Render(m)
		if sz[0] == 120 && !strings.Contains(ansi.Strip(out), "held 7") {
			t.Errorf("%v: runs box lacks held 7", sz)
		}
		goldenFile(t, fmt.Sprintf("scanner-page-held-%dx%d", sz[0], sz[1]), out)
	}
}

func TestScannerRunLinesCleanOutcome(t *testing.T) {
	m := Model{scRuns: []ScannerRunRow{{Key: "r", Outcome: "x\x1b[31m", Held: 2}}}
	out := strings.Join(scannerRunLines(m, glyphs{}, 100), "\n")
	if strings.Contains(out, "\x1b") || !strings.Contains(out, "held 2") {
		t.Errorf("run line not cleaned: %q", out)
	}
}
