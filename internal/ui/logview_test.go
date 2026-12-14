package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func seqsOf(n int) []uint64 { return seqRange(n) }

func TestViewportFollowAndScroll(t *testing.T) {
	var v logViewport
	seqs, rows := seqsOf(50), 10
	if v.top(seqs, rows) != 40 {
		t.Fatal("a new viewport must follow the end")
	}
	v.scrollBy(seqs, rows, -1)
	if !v.off || v.top(seqs, rows) != 39 {
		t.Fatalf("up must pause: off=%v top=%d", v.off, v.top(seqs, rows))
	}
	v.scrollBy(seqs, rows, 100)
	if v.top(seqs, rows) != 40 || !v.off {
		t.Fatal("reaching the bottom must keep autoscroll off")
	}
	v.handle("autoscroll", seqs, rows, true)
	if v.off {
		t.Fatal("s must resume")
	}
	v.handle("autoscroll", seqs, rows, true)
	if !v.off || v.top(seqs, rows) != 40 {
		t.Fatal("s must pause where the view is")
	}
	v.handle("scroll_top", seqs, rows, true)
	if v.top(seqs, rows) != 0 || !v.off {
		t.Fatal("g goes to the top and pauses")
	}
	v.handle("scroll_page_down", seqs, rows, true)
	if v.top(seqs, rows) != 9 {
		t.Fatalf("page down moves rows-1, got %d", v.top(seqs, rows))
	}
	v.handle("scroll_bottom", seqs, rows, true)
	if v.off {
		t.Fatal("G must resume")
	}
	// Empty and short logs.
	var e logViewport
	e.handle("scroll_up", nil, rows, true)
	e.handle("scroll_top", nil, rows, true)
	if e.top(nil, rows) != 0 || e.top(seqsOf(3), rows) != 0 {
		t.Fatal("empty or short log must sit at 0")
	}
	// A file that does not grow: s does nothing, G goes to the bottom.
	f := logViewport{off: true}
	f.handle("autoscroll", seqs, rows, false)
	if !f.off {
		t.Fatal("s on a file that does not grow must do nothing")
	}
	f.handle("scroll_bottom", seqs, rows, false)
	if f.top(seqs, rows) != 40 || !f.off {
		t.Fatal("G on a static file goes to the bottom")
	}
	if strings.Contains(ansi.Strip(f.indicator(false, logPrefs{}, 80)), "Autoscroll:On") {
		t.Fatal("a static file shows autoscroll off")
	}
}

func TestViewportAnchorSurvivesTrimming(t *testing.T) {
	// Entries 1..30 with two lines each; anchor entry 12, second line.
	var seqs []uint64
	for s := uint64(1); s <= 30; s++ {
		seqs = append(seqs, s, s)
	}
	var v logViewport
	v.setTop(seqs, 23) // entry 12, sub 1
	if v.seq != 12 || v.sub != 1 {
		t.Fatalf("anchor = %d/%d", v.seq, v.sub)
	}
	// The front is trimmed by five entries and entries are appended.
	var after []uint64
	for s := uint64(6); s <= 40; s++ {
		after = append(after, s, s)
	}
	if got := v.top(after, 5); got != 13 || after[got] != 12 {
		t.Fatalf("top = %d (entry %d)", got, after[got])
	}
	// The anchored entry itself is trimmed: the view clamps to the first one left.
	var gone []uint64
	for s := uint64(20); s <= 40; s++ {
		gone = append(gone, s, s)
	}
	if got := v.top(gone, 5); got != 0 {
		t.Fatalf("trimmed anchor: top = %d", got)
	}
}

func TestReplaceTail(t *testing.T) {
	old := []string{"a", "b", "c", "d"}
	seqs := seqRange(4)
	got := replaceTail(old, seqs, []string{"c", "d", "e"})
	if fmt.Sprint(got) != "[3 4 5]" {
		t.Errorf("shifted window: %v", got)
	}
	got = replaceTail(old, seqs, []string{"a", "b", "c", "d", "e"})
	if fmt.Sprint(got) != "[1 2 3 4 5]" {
		t.Errorf("append: %v", got)
	}
	got = replaceTail(old, seqs, []string{"x", "y"})
	if fmt.Sprint(got) != "[5 6]" {
		t.Errorf("no overlap: %v", got)
	}
	if got = replaceTail(nil, nil, []string{"x"}); fmt.Sprint(got) != "[1]" {
		t.Errorf("first load: %v", got)
	}
}

func TestLogCacheHitsAndMisses(t *testing.T) {
	var es []AgentEntry
	for i := 0; i < 100; i++ {
		es = append(es, ent(AgentLine{Kind: "tool", Tool: "Read", Arg: fmt.Sprintf("file%03d", i)}))
	}
	src := &fakeAgentLog{res: AgentLogResult{State: LogRunning, Entries: es}}
	m := load(t, logModel(160, 45, "running", src))
	m.logCache = &linesCache{}
	w, _ := m.logWidthRows()
	m.logAllLines(w)
	if m.logCache.builds != 1 {
		t.Fatalf("builds = %d", m.logCache.builds)
	}
	Render(m)
	m, _ = send(m, "up", "up", "pgup")
	Render(m)
	if m.logCache.builds != 1 {
		t.Errorf("scrolling rebuilt the lines: %d builds", m.logCache.builds)
	}
	m.logAllLines(w - 1)
	if m.logCache.builds != 2 {
		t.Errorf("width change must miss: %d", m.logCache.builds)
	}
	m.logMode = modeRaw
	m.logAllLines(w - 1)
	if m.logCache.builds != 3 {
		t.Errorf("raw toggle must miss: %d", m.logCache.builds)
	}
	m.logMode = modeParsed
	es = append(es, ent(AgentLine{Kind: "tool", Tool: "Read", Arg: "file100"}))
	src.res.Entries = es
	m = load(t, m)
	m.logAllLines(w - 1)
	if m.logCache.builds < 4 {
		t.Errorf("a new entry must miss: %d", m.logCache.builds)
	}
}

func TestLogTabAnchoredAcrossTrimAndMerge(t *testing.T) {
	var es []AgentEntry
	for i := 0; i < 100; i++ {
		es = append(es, ent(AgentLine{Kind: "tool", Tool: "Read", Arg: fmt.Sprintf("file%03d", i)}))
	}
	src := &fakeAgentLog{res: AgentLogResult{State: LogRunning, Entries: es}}
	m := load(t, logModel(160, 45, "running", src))
	m, _ = send(m, "g", "pgdown")
	w, rows := m.logWidthRows()
	topText := func(m Model) string {
		all, seqs := m.logAllLines(w)
		return all[m.logVP.top(seqs, rows)]
	}
	want := topText(m)
	// Output arrives and the front is trimmed by the entry cap.
	m.logEntries = append([]logEntry(nil), m.logEntries...)
	var more []AgentEntry
	for i := 100; i < 100+logMaxEntries; i++ {
		more = append(more, ent(AgentLine{Kind: "tool", Tool: "Read", Arg: fmt.Sprintf("file%03d", i)}))
	}
	// The anchored entry (early in the log) is kept while the cap allows it.
	m.mergeTail(more[:50])
	if got := topText(m); got != want {
		t.Errorf("view moved on merge:\n%q\n%q", want, got)
	}
	m.mergeTail(more)
	if len(m.logEntries) > logMaxEntries {
		t.Fatalf("cap not applied: %d", len(m.logEntries))
	}
	// The anchored entry has been trimmed: no panic, the first remaining line shows.
	_ = Render(m)
	all, seqs := m.logAllLines(w)
	if len(all) == 0 || seqs[m.logVP.top(seqs, rows)] != m.logEntries[0].Seq {
		t.Errorf("trimmed anchor must clamp to the start")
	}
}

func TestIndicatorDimWhenOff(t *testing.T) {
	var v logViewport
	if got := ansi.Strip(v.indicator(true, logPrefs{}, 80)); got != "Autoscroll:On  FullScreen:Off  Wrap:Mixed" {
		t.Errorf("indicator = %q", got)
	}
	v.off = true
	if got := ansi.Strip(v.indicator(true, logPrefs{}, 80)); got != "Autoscroll:Off  FullScreen:Off  Wrap:Mixed" {
		t.Errorf("indicator = %q", got)
	}
	if got := ansi.StringWidth(v.indicator(true, logPrefs{}, 12)); got > 12 {
		t.Errorf("indicator not truncated: %d", got)
	}
}
