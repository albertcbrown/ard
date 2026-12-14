package ui

import (
	"fmt"
	"strings"
	"testing"
)

func TestMarksAddDedupAndCap(t *testing.T) {
	var ms logMarks
	ms.add(3)
	if ms.add(3) || len(ms) != 1 {
		t.Fatalf("repeat stacked: %v", ms)
	}
	for i := uint64(4); i < 60; i++ {
		ms.add(i)
	}
	if len(ms) != maxMarks || ms[0] != 60-maxMarks {
		t.Errorf("cap: len %d first %d", len(ms), ms[0])
	}
	ms.prune(55)
	if ms[0] != 55 {
		t.Errorf("prune: %v", ms)
	}
}

func TestInsertMarksAlignment(t *testing.T) {
	lines := []string{"a", "b", "c", "d"}
	seqs := []uint64{1, 2, 2, 3}
	out, oseq := insertMarks(lines, seqs, logMarks{2, 3}, 40, true)
	if len(out) != 6 || len(oseq) != 6 {
		t.Fatalf("lines %v", out)
	}
	if !strings.Contains(out[3], "mark") || oseq[3] != 2 || out[2] != "c" || !strings.Contains(out[5], "mark") || oseq[5] != 3 {
		t.Errorf("marker placement: %q %v", out, oseq)
	}
}

func markedTab(t *testing.T, w, h int) Model {
	var es []AgentEntry
	for i := 0; i < 5; i++ {
		es = append(es, ent(AgentLine{Kind: "tool", Tool: "Read", Arg: fmt.Sprintf("file%03d", i)}))
	}
	src := &fakeAgentLog{res: AgentLogResult{State: LogRunning, Entries: es}}
	m := load(t, logModel(w, h, "running", src))
	m, _ = send(m, "m")
	return m
}

func TestMarkSurvivesTailMerge(t *testing.T) {
	m := markedTab(t, 160, 45)
	if len(m.logMarks) != 1 || !strings.Contains(plain(m), "mark") {
		t.Fatalf("no mark: %v", m.logMarks)
	}
	n := len(m.logEntries)
	src := m.agentLog.(*fakeAgentLog)
	src.res.Entries = append(src.res.Entries, ent(AgentLine{Kind: "tool", Tool: "Read", Arg: "later"}))
	m = load(t, m)
	if len(m.logEntries) != n+1 || len(m.logMarks) != 1 {
		t.Fatalf("entries %d marks %v", len(m.logEntries), m.logMarks)
	}
	out := plain(m)
	i, j, k := strings.Index(out, "file004"), strings.Index(out, "mark"), strings.Index(out, "later")
	if !(i < j && j < k) {
		t.Errorf("mark not between file004 and later:\n%s", out)
	}
	m, _ = send(m, "m")
	m, _ = send(m, "m")
	if len(m.logMarks) != 2 {
		t.Errorf("repeat m stacked: %v", m.logMarks)
	}
}

func TestMarkPrunedOnTrim(t *testing.T) {
	m := markedTab(t, 160, 45)
	src := m.agentLog.(*fakeAgentLog)
	for i := 0; i < logMaxEntries+10; i++ {
		src.res.Entries = append(src.res.Entries, ent(AgentLine{Kind: "tool", Tool: "Read", Arg: fmt.Sprintf("n%04d", i)}))
	}
	m = load(t, m)
	if len(m.logEntries) > logMaxEntries {
		t.Fatalf("not trimmed: %d", len(m.logEntries))
	}
	if len(m.logMarks) != 0 {
		t.Errorf("trimmed mark kept: %v", m.logMarks)
	}
}

func TestMarkJobPagePrunedOnTrim(t *testing.T) {
	m, _, al := liveJob(t, 120, 30)
	m, _ = jpress(m, "m")
	if len(m.jobMarks) != 1 {
		t.Fatalf("no mark: %v", m.jobMarks)
	}
	al.res.Entries = window(1, 3)
	for i := 0; i < logMaxEntries+10; i++ {
		al.res.Entries = append(al.res.Entries, textEnt(fmt.Sprintf("more %d", i)))
	}
	m = tick(m)
	if len(m.jobLog.entries) > logMaxEntries {
		t.Fatalf("not trimmed: %d", len(m.jobLog.entries))
	}
	if len(m.jobMarks) != 0 {
		t.Errorf("trimmed mark kept: %v", m.jobMarks)
	}
}

func TestMarkWithFilter(t *testing.T) {
	var es []AgentEntry
	for _, s := range []string{"alpha one", "beta two", "alpha three"} {
		es = append(es, ent(AgentLine{Kind: "text", Text: s}))
	}
	src := &fakeAgentLog{res: AgentLogResult{State: LogRunning, Entries: es}}
	m := load(t, logModel(160, 45, "running", src))
	m, _ = send(m, "m")
	src.res.Entries = append(src.res.Entries, ent(AgentLine{Kind: "text", Text: "alpha four"}))
	m = load(t, m)
	// the mark is on the last entry; filtering it out must keep the mark
	m.logFilter.re, m.logFilter.pat = compileFilter("beta")
	m.logFilter.mode = filterHide
	out := plain(m)
	if strings.Contains(out, "alpha") || !strings.Contains(out, "beta two") || !strings.Contains(out, "mark") {
		t.Errorf("filtered view lost the mark:\n%s", out)
	}
	if strings.Index(out, "beta two") > strings.Index(out, "mark") {
		t.Errorf("mark not after the nearest earlier visible line:\n%s", out)
	}
	m.logFilter.clear()
	m.logMode = modeRaw
	if out := plain(m); !strings.Contains(out, "mark") {
		t.Errorf("raw view lost the mark:\n%s", out)
	}
}

func TestMarkFinishedAndEmptyToast(t *testing.T) {
	src := &fakeAgentLog{res: AgentLogResult{State: LogRedacted, Entries: []AgentEntry{ent(AgentLine{Kind: "text", Text: "hi"})}}}
	m := load(t, logModel(160, 45, "done", src))
	m, _ = send(m, "m")
	if len(m.logMarks) != 0 || !strings.Contains(m.toast, "only for live") {
		t.Errorf("finished: toast %q marks %v", m.toast, m.logMarks)
	}
	live := &fakeAgentLog{res: AgentLogResult{State: LogRunning}}
	m = load(t, logModel(160, 45, "running", live))
	m, _ = send(m, "m")
	if m.toast != "nothing to mark yet" {
		t.Errorf("empty: toast %q", m.toast)
	}
}

func TestMarkDroppedOnJobSwitch(t *testing.T) {
	m := markedTab(t, 160, 45)
	m.logKey = "other"
	m = load(t, m)
	if len(m.logMarks) != 0 {
		t.Errorf("marks kept: %v", m.logMarks)
	}
}

func TestMarkCache(t *testing.T) {
	m := markedTab(t, 160, 45)
	m.logAllLines(160)
	b := m.logCache.builds
	m.logAllLines(160)
	if m.logCache.builds != b {
		t.Error("repeat missed the cache")
	}
	m.logMarks.add(99)
	m.logAllLines(160)
	if m.logCache.builds != b+1 {
		t.Error("new mark did not miss")
	}
}

func TestMarkGoldens(t *testing.T) {
	for _, w := range []int{100, 120, 160} {
		goldenFile(t, fmt.Sprintf("log-mark-%dx30", w), Render(markedTab(t, w, 30)))
	}
	m := markedTab(t, 80, 24)
	m, _ = send(m, "f")
	goldenFile(t, "log-mark-full-80x24", Render(m))
}

func TestMarkJobPage(t *testing.T) {
	m, _, al := liveJob(t, 80, 24)
	m, _ = jpress(m, "m")
	if len(m.jobMarks) != 1 || !strings.Contains(plain(m), "mark") {
		t.Fatalf("job page mark: %v", m.jobMarks)
	}
	goldenFile(t, "job-mark-80x24", Render(m))
	m2, _, _ := liveJob(t, 120, 30)
	m2, _ = jpress(m2, "m")
	goldenFile(t, "job-mark-120x30", Render(m2))
	al.res.Entries = window(1, 3)
	m, _ = jpress(m, "esc")
	m, _ = press(m, "enter")
	if len(m.jobMarks) != 0 {
		t.Errorf("marks kept on reopen: %v", m.jobMarks)
	}
}

func TestMarkScannerToast(t *testing.T) {
	m := scLogModel(t)
	m, _ = mdPress(m, "m")
	if !strings.Contains(m.toast, "live job logs") {
		t.Errorf("toast %q", m.toast)
	}
	goldenFile(t, "scanner-mark-80x24", Render(m))
}
