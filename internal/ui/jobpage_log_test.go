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
	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/snapshot"
)

// textEnt is an agent entry with one text line.
func textEnt(s string) AgentEntry { return ent(AgentLine{Kind: "text", Text: s}) }

func window(from, to int) []AgentEntry {
	var w []AgentEntry
	for i := from; i <= to; i++ {
		w = append(w, textEnt(fmt.Sprintf("tail line %d", i)))
	}
	return w
}

// liveJob opens the log of a running job with a fake tail source.
func liveJob(t *testing.T, w, h int) (Model, *fakeJobs, *fakeAgentLog) {
	t.Helper()
	src := baseJobs()
	src.facts.Status, src.facts.End, src.facts.Duration = "running", time0, 0
	al := &fakeAgentLog{res: AgentLogResult{State: LogRunning, Entries: window(1, 3)}}
	m := openedJob(t, w, h, src).WithAgentLog(al)
	m, _ = press(m, "down")
	m, cmd := press(m, "enter")
	m.jobLogMode = modeParsed // the existing tests cover the one-row view
	if !m.jobLive {
		t.Fatal("a running job's log must open live")
	}
	return jrun(m, cmd), src, al
}

var time0 = baseJobs().facts.Start

func tick(m Model) Model {
	if m.take == nil {
		m.take = func(context.Context) snapshot.Snapshot { return snapshot.Snapshot{} }
	}
	next, cmd := m.Update(tickMsg{})
	return jrun(next.(Model), cmd)
}

func plain(m Model) string { return ansi.Strip(Render(m)) }

func TestJobLogLiveTail(t *testing.T) {
	m, _, al := liveJob(t, 120, 30)
	if out := plain(m); !strings.Contains(out, "tail line 3") || !strings.Contains(out, "Autoscroll:On") {
		t.Fatalf("first window:\n%s", out)
	}
	for i := 1; i <= 3; i++ {
		al.res.Entries = window(1+i*3, 3+i*3)
		al.res.Entries = append(window(3*i, 3*i), al.res.Entries...) // overlap with the held end
		m = tick(m)
		if out := plain(m); !strings.Contains(out, fmt.Sprintf("tail line %d", 3+i*3)) {
			t.Fatalf("tick %d:\n%s", i, out)
		}
	}
	if len(m.jobLog.entries) != 12 {
		t.Errorf("held %d entries, want 12 (overlap merged)", len(m.jobLog.entries))
	}
}

func TestJobLogPauseFollow(t *testing.T) {
	m, _, al := liveJob(t, 100, 14)
	al.res.Entries = window(1, 40)
	m = tick(m)
	m, _ = jpress(m, "pgup")
	if out := plain(m); !strings.Contains(out, "Autoscroll:Off") {
		t.Fatalf("want paused:\n%s", out)
	}
	al.res.Entries = window(1, 50)
	m = tick(m)
	if out := plain(m); strings.Contains(out, "tail line 50") {
		t.Errorf("a paused view must not follow:\n%s", out)
	}
	m, _ = jpress(m, "G")
	if out := plain(m); !strings.Contains(out, "Autoscroll:On") || !strings.Contains(out, "tail line 50") {
		t.Fatalf("G must follow:\n%s", out)
	}
	m, _ = jpress(m, "v")
	if out := plain(m); !strings.Contains(out, "· raw") || !strings.Contains(out, `"k":"text"`) {
		t.Errorf("v must show raw:\n%s", out)
	}
}

func TestJobLogSwitchOnEnd(t *testing.T) {
	for _, committed := range []bool{true, false} {
		m, src, al := liveJob(t, 120, 30)
		src.facts.Status, src.facts.End = "done", time0.Add(time.Minute)
		if !committed {
			src.files[1] = JobFile{Label: "log"}
		}
		al.res = AgentLogResult{State: LogRunning, Entries: window(1, 5)} // a stale tail answer
		m = tick(m)
		out := plain(m)
		if m.jobLive || len(m.jobLog.entries) != 0 || strings.Contains(out, "tail line") {
			t.Fatalf("finished job must drop the tail:\n%s", out)
		}
		want := "redacted log line"
		if !committed {
			want = NoRedactedCopy
		}
		if !strings.Contains(out, want) {
			t.Errorf("committed=%v: want %q:\n%s", committed, want, out)
		}
		if committed && !strings.Contains(out, "finished") {
			t.Errorf("want finished marker:\n%s", out)
		}
	}
}

func TestJobLogNeverLeaksTail(t *testing.T) {
	secret := "SECRET-" + strings.Repeat("Z", 8)
	m, src, al := liveJob(t, 120, 30)
	al.res.Entries = []AgentEntry{textEnt("note " + secret)}
	m = tick(m)
	if !strings.Contains(plain(m), secret) {
		t.Fatal("the live view should show the tail")
	}
	for _, k := range []string{"G", "v", "i", "pgup", "pgdown"} {
		var cmd tea.Cmd
		m, cmd = jpress(m, k)
		if cmd != nil {
			t.Errorf("key %q returned a command", k)
		}
		if m.toast != "" || strings.Contains(m.toast, secret) {
			t.Errorf("toast = %q", m.toast)
		}
	}
	for _, e := range m.snap.Events {
		if strings.Contains(e.Msg+e.Attrs, secret) {
			t.Errorf("event holds the tail: %+v", e)
		}
	}
	// A finished job never renders tail content, even if the source answers with it.
	src.facts.Status = "done"
	m = tick(m)
	if strings.Contains(plain(m), secret) {
		t.Errorf("finished job shows the tail:\n%s", plain(m))
	}
	// A source error is cleaned and shown without the tail.
	m2, _, al2 := liveJob(t, 120, 30)
	al2.err = errors.New("boom\x1b[31m")
	m2 = tick(m2)
	if out := Render(m2); !strings.Contains(ansi.Strip(out), "agent log: boom") || strings.Contains(out, "\x1b[31m") {
		t.Errorf("error view:\n%s", ansi.Strip(out))
	}
}

func TestJobPromptHeaderCollapse(t *testing.T) {
	live, _, _ := liveJob(t, 120, 30)
	src := baseJobs()
	m := openedJob(t, 120, 30, src)
	m, _ = press(m, "down")
	m, cmd := press(m, "enter")
	committed := jrun(m, cmd)
	for name, m := range map[string]Model{"live": live, "committed": committed} {
		out := plain(m)
		if !strings.Contains(out, "▾ prompt") || !strings.Contains(out, "You are the engineer.") {
			t.Fatalf("%s: expanded header missing:\n%s", name, out)
		}
		if strings.Index(out, "▾ prompt") > strings.Index(out, "tail line 1")+1 && name == "live" {
			t.Errorf("%s: header must come before the log", name)
		}
		m, _ = jpress(m, "i")
		out = plain(m)
		if !strings.Contains(out, "▸ prompt (") || strings.Contains(out, "Be brief.") {
			t.Fatalf("%s: collapsed header:\n%s", name, out)
		}
		m, _ = jpress(m, "i")
		if !strings.Contains(plain(m), "Be brief.") {
			t.Errorf("%s: z must expand again", name)
		}
	}
}

func TestJobPromptFile(t *testing.T) {
	src := baseJobs()
	src.prompt.RolePrompt = "role\x1b[31m text\x07"
	m := openedJob(t, 120, 40, src)
	m, _ = press(m, "down")
	m, _ = press(m, "down")
	m, cmd := press(m, "enter")
	m = jrun(m, cmd)
	raw := Render(m)
	out := ansi.Strip(raw)
	for _, w := range []string{"role text", "User message (partly rebuilt)", "Input files (untrusted, names only)", ".ard-input/7/issue.md"} {
		if !strings.Contains(out, w) {
			t.Errorf("missing %q:\n%s", w, out)
		}
	}
	if strings.Contains(raw, "\x1b[31m") || strings.Contains(raw, "\x07") {
		t.Error("control characters reached the frame")
	}
}

func TestJobPromptErrors(t *testing.T) {
	src := baseJobs()
	src.prompt = JobPrompt{Note: "role prompt not found in the clone"}
	m := openedJob(t, 120, 40, src)
	m, _ = press(m, "down")
	m, _ = press(m, "down")
	m, cmd := press(m, "enter")
	if out := plain(jrun(m, cmd)); !strings.Contains(out, "role prompt not found") || !strings.Contains(out, "(not available)") {
		t.Errorf("note missing:\n%s", out)
	}
	src = baseJobs()
	src.perr = errors.New("clone gone")
	m = openedJob(t, 120, 40, src)
	m, _ = press(m, "down")
	m, _ = press(m, "down")
	m, cmd = press(m, "enter")
	if out := plain(jrun(m, cmd)); !strings.Contains(out, "cannot read file: clone gone") {
		t.Errorf("error missing:\n%s", out)
	}
}

func TestJobLogGolden(t *testing.T) {
	logOf := func(w, h int, nocopy, fold bool) Model {
		m, src, _ := liveJob(t, w, h)
		_ = src
		if fold {
			m, _ = jpress(m, "i")
		}
		return m
	}
	finished := func(nocopy bool) Model {
		src := baseJobs()
		if nocopy {
			src.files[1] = JobFile{Label: "log"}
		}
		m := openedJob(t, 120, 30, src)
		m, _ = press(m, "down")
		m, cmd := press(m, "enter")
		return jrun(m, cmd)
	}
	cases := map[string]Model{
		"job-livelog-120x30":      logOf(120, 30, false, false),
		"job-livelog-80x24":       logOf(80, 24, false, false),
		"job-livelog-fold-120x30": logOf(120, 30, false, true),
		"job-prompt-120x30": func() Model {
			m := openedJob(t, 120, 30, baseJobs())
			m, _ = press(m, "down")
			m, _ = press(m, "down")
			m, c := press(m, "enter")
			return jrun(m, c)
		}(),
		"job-finlog-120x30":       finished(false),
		"job-finlog-nocopy-80x24": finished(true),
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
