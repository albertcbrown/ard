package servecmd

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/executor"
	"github.com/albertcbrown/ard/internal/scanner"
	"github.com/albertcbrown/ard/internal/snapshot"
	"github.com/albertcbrown/ard/internal/state"
	"github.com/albertcbrown/ard/internal/state/scannerdb"
	"github.com/albertcbrown/ard/internal/ui"
)

type fakeScannerStore struct {
	jobs  map[string]state.Job
	list  []state.Job
	spend map[time.Duration]map[state.RoleKey]state.Spend // keyed by window length
	now   time.Time
}

func (f *fakeScannerStore) Job(_ context.Context, id string) (state.Job, error) {
	j, ok := f.jobs[id]
	if !ok {
		return state.Job{}, state.ErrNotFound
	}
	return j, nil
}
func (f *fakeScannerStore) JobUsage(context.Context, string) (state.JobUsage, error) {
	return state.JobUsage{}, nil
}
func (f *fakeScannerStore) ScannerJobs(context.Context, string, int) ([]state.Job, error) {
	return f.list, nil
}
func (f *fakeScannerStore) SpendSince(_ context.Context, from time.Time) (map[state.RoleKey]state.Spend, state.Spend, error) {
	return f.spend[f.now.Sub(from)], state.Spend{}, nil
}

type fakeScannerDB struct {
	runs []scannerdb.Run
	fnds []scannerdb.Finding
	meta map[string]string
}

func (f fakeScannerDB) Meta(_ context.Context, k string) (string, error) {
	if v, ok := f.meta[k]; ok {
		return v, nil
	}
	return "", scannerdb.ErrNotFound
}

func (f fakeScannerDB) Runs(context.Context, int) ([]scannerdb.Run, error) { return f.runs, nil }
func (f fakeScannerDB) Findings(context.Context) ([]scannerdb.Finding, error) {
	return f.fnds, nil
}

func newTestScannerSource(st *fakeScannerStore, db fakeScannerDB) *scannerInfoSource {
	return &scannerInfoSource{store: st, now: func() time.Time { return st.now },
		db:     func(context.Context, string) (scannerRuns, error) { return db, nil },
		titles: func() map[int]string { return map[int]string{7: "open one", 8: "other"} }}
}

func TestScannerInfoRunsSpendIssues(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	key := state.RoleKey{Stage: "scanner", Role: "cve"}
	day, week, month := 24*time.Hour, 7*24*time.Hour, 30*24*time.Hour
	st := &fakeScannerStore{now: now,
		jobs: map[string]state.Job{},
		list: []state.Job{
			{ID: "JRUN", Stage: "scanner", Role: "cve", Status: state.StatusRunning, CreatedAt: now.Add(-time.Minute)},
			{ID: "JLIM", Stage: "scanner", Role: "cve", Status: state.StatusFailed, CreatedAt: now.Add(-3 * time.Hour), EndedAt: now.Add(-3 * time.Hour)},
			{ID: "JOK", Stage: "scanner", Role: "cve", Status: state.StatusDone, CreatedAt: now.Add(-2 * time.Hour)},
		},
		spend: map[time.Duration]map[state.RoleKey]state.Spend{
			day:   {key: {USD: 1}, {Stage: "worker", Role: "cve"}: {USD: 99}},
			week:  {key: {USD: 2}},
			month: {key: {USD: 3, Unpriced: 1}},
		}}
	t1 := now.Add(-2 * time.Hour)
	db := fakeScannerDB{
		runs: []scannerdb.Run{{ID: 5, StartedAt: t1, Outcome: "ok", SHA: "abc", JobID: "JOK"}, {ID: 4, StartedAt: t1.Add(-time.Hour), Outcome: "scan_failed"}},
		fnds: []scannerdb.Finding{
			{Fingerprint: "a", Issue: 8, Status: scannerdb.StatusFixed, LastSeen: now},
			{Fingerprint: "b", Issue: 7, Status: scannerdb.StatusOpen, LastSeen: now.Add(-time.Hour)},
			{Fingerprint: "c", Issue: 7, Status: scannerdb.StatusGone, LastSeen: now.Add(-2 * time.Hour)},
		},
	}
	f, rows, issues, err := newTestScannerSource(st, db).Scanner(t.Context(), "cve")
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, r := range rows {
		keys = append(keys, r.Key)
	}
	if got := strings.Join(keys, ","); got != "JRUN,JOK,run-4,JLIM" {
		t.Errorf("rows = %s", got)
	}
	if !rows[0].Running || rows[0].Outcome != "running" || rows[3].Outcome != "failed" {
		t.Errorf("rows = %+v", rows)
	}
	if f.Spend24h == nil || *f.Spend24h != 1 || *f.Spend7d != 2 || f.Spend30d != nil || f.SpendNote != "" {
		t.Errorf("spend = %v %v %v %q", f.Spend24h, f.Spend7d, f.Spend30d, f.SpendNote)
	}
	if f.LastOutcome != "ok" || f.LastSHA != "abc" {
		t.Errorf("facts = %+v", f)
	}
	if len(issues) != 2 || issues[0].Issue != 7 || !issues[0].Open || issues[0].Findings != 2 || issues[0].Title != "open one" || issues[1].Issue != 8 {
		t.Errorf("issues = %+v", issues)
	}

	st.spend = nil // no usage rows at all: an exec scanner
	f, _, _, _ = newTestScannerSource(st, db).Scanner(t.Context(), "cve")
	if f.Spend24h != nil || f.SpendNote != "n/a (no LLM usage)" {
		t.Errorf("exec scanner spend = %v %q", f.Spend24h, f.SpendNote)
	}
}

func TestScannerInfoRunLog(t *testing.T) {
	secret := "tok" + "en-" + strings.Repeat("Zx9", 6)
	dir := t.TempDir()
	st := &fakeScannerStore{jobs: map[string]state.Job{}}
	add := func(id string, status state.Status, files map[string]string) string {
		lp := filepath.Join(dir, id+".log")
		h, _ := json.Marshal(executor.Handle{JobID: id, LogPath: lp})
		st.jobs[id] = state.Job{ID: id, Stage: "scanner", Role: "cve", Status: status, Handle: h}
		for suffix, c := range files {
			if err := os.WriteFile(lp+suffix, []byte(c), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		return lp
	}
	add("running", state.StatusRunning, map[string]string{"": "RAW " + secret, scanner.TailSuffix: "tail text"})
	add("redacted", state.StatusDone, map[string]string{"": "clean text", scanner.RedactedSuffix: "x"})
	add("both", state.StatusDone, map[string]string{"": "RAW " + secret, scanner.RedactedSuffix: "x", scanner.UnredactedSuffix: "x"})
	add("nomarker", state.StatusDone, map[string]string{"": "RAW " + secret})
	add("expired", state.StatusDone, nil)
	add("finishedtail", state.StatusDone, map[string]string{"": "RAW " + secret, scanner.TailSuffix: "tail " + secret})
	st.jobs["other"] = state.Job{ID: "other", Stage: "scanner", Role: "x", Status: state.StatusDone}
	big := add("big", state.StatusDone, map[string]string{scanner.RedactedSuffix: "x"})
	if err := os.WriteFile(big, make([]byte, maxJobFile+1), 0o600); err != nil {
		t.Fatal(err)
	}
	src := newTestScannerSource(st, fakeScannerDB{})

	for _, c := range []struct {
		key, state, content string
	}{
		{"running", ui.LogRunning, "tail text"},
		{"redacted", ui.LogRedacted, "clean text"},
		{"both", ui.LogWithheld, ""},
		{"nomarker", ui.LogWithheld, ""},
		{"expired", ui.LogExpired, ""},
		{"finishedtail", ui.LogWithheld, ""},
		{"run-3", ui.LogNone, ""},
	} {
		r, err := src.RunLog(t.Context(), "cve", c.key)
		if err != nil || r.State != c.state || r.Content != c.content {
			t.Errorf("%s: %+v, %v", c.key, r, err)
		}
		if strings.Contains(r.Content+r.Note, secret) {
			t.Errorf("%s: the raw log leaked", c.key)
		}
	}
	if _, err := src.RunLog(t.Context(), "cve", "other"); err == nil {
		t.Error("a job of another scanner was readable")
	}
	if _, err := src.RunLog(t.Context(), "cve", "missing"); err == nil {
		t.Error("an unknown job was readable")
	}
	if _, err := src.RunLog(t.Context(), "cve", "big"); err == nil || !strings.Contains(err.Error(), "1 MiB") {
		t.Errorf("big log err = %v", err)
	}
	// A running job with no tail yet shows an empty running log, never the raw log.
	if err := os.Remove(filepath.Join(dir, "running.log"+scanner.TailSuffix)); err != nil {
		t.Fatal(err)
	}
	if r, _ := src.RunLog(t.Context(), "cve", "running"); r.State != ui.LogRunning || r.Content != "" {
		t.Errorf("no tail yet: %+v", r)
	}
}

func TestScannerInfoHealth(t *testing.T) {
	st := &fakeScannerStore{now: time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC), jobs: map[string]state.Job{}}
	for _, c := range []struct {
		name    string
		meta    map[string]string
		failing int
		lastOK  bool
		err     string
	}{
		{"missing keys", nil, 0, false, ""},
		{"failing", map[string]string{"fail_count": "3", "last_ok": "1700000000", "last_error": "boom"}, 3, true, "boom"},
		{"bad numbers", map[string]string{"fail_count": "x", "last_ok": "y"}, 0, false, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, _, _, err := newTestScannerSource(st, fakeScannerDB{meta: c.meta}).Scanner(t.Context(), "lts")
			if err != nil {
				t.Fatal(err)
			}
			if f.Failing != c.failing || f.LastOK.IsZero() == c.lastOK || f.LastError != c.err {
				t.Errorf("facts = %+v", f)
			}
		})
	}
}

func TestFailingThresholdsAgree(t *testing.T) {
	if scanner.FailingThreshold != snapshot.FailingThreshold {
		t.Fatalf("scanner %d != snapshot %d", scanner.FailingThreshold, snapshot.FailingThreshold)
	}
}

func intp(n int) *int { return &n }

func TestHeldStreak(t *testing.T) {
	t0 := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	run := func(h int, outcome string) scannerdb.Run {
		return scannerdb.Run{StartedAt: t0.Add(time.Duration(h) * time.Hour), Outcome: outcome}
	}
	for _, tt := range []struct {
		name   string
		runs   []scannerdb.Run // newest first
		n      int
		since  time.Time
		global bool
	}{
		{"no runs", nil, 0, time.Time{}, false},
		{"one held run", []scannerdb.Run{run(3, "dropped_backpressure"), run(2, "ok")}, 1, t0.Add(3 * time.Hour), false},
		{"three held after ok", []scannerdb.Run{run(5, "dropped_backpressure"), run(4, "dropped_backpressure"), run(3, "dropped_backpressure"), run(2, "ok"), run(1, "dropped_backpressure")}, 3, t0.Add(3 * time.Hour), false},
		{"global cap", []scannerdb.Run{run(2, "dropped_global_cap"), run(1, "dropped_backpressure")}, 2, t0.Add(time.Hour), true},
		{"newest ok clears", []scannerdb.Run{run(2, "ok"), run(1, "dropped_backpressure")}, 0, time.Time{}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			n, since, global := heldStreak(tt.runs)
			if n != tt.n || !since.Equal(tt.since) || global != tt.global {
				t.Errorf("heldStreak = %d %v %v, want %d %v %v", n, since, global, tt.n, tt.since, tt.global)
			}
		})
	}
}

func TestCreatedWindows(t *testing.T) {
	now := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	ago := func(d time.Duration, c *int) scannerdb.Run {
		return scannerdb.Run{StartedAt: now.Add(-d), Outcome: "ok", Created: c}
	}
	day := 24 * time.Hour
	for _, tt := range []struct {
		name    string
		runs    []scannerdb.Run
		d7, d30 int
	}{
		{"none", nil, 0, 0},
		{"windows", []scannerdb.Run{ago(day, intp(2)), ago(6*day, intp(2)), ago(8*day, intp(5)), ago(29*day, intp(1)), ago(31*day, intp(9))}, 4, 10},
		{"NULL counts as 0", []scannerdb.Run{ago(day, nil), ago(2*day, intp(3))}, 3, 3},
	} {
		t.Run(tt.name, func(t *testing.T) {
			d7, d30 := createdWindows(tt.runs, now)
			if d7 != tt.d7 || d30 != tt.d30 {
				t.Errorf("createdWindows = %d, %d, want %d, %d", d7, d30, tt.d7, tt.d30)
			}
		})
	}
}

func TestBacklog(t *testing.T) {
	t0 := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	for _, tt := range []struct {
		name string
		runs []scannerdb.Run
		want *int
		at   time.Time
	}{
		{"none recorded", nil, nil, time.Time{}},
		{"old rows only", []scannerdb.Run{{StartedAt: t0, Outcome: "ok"}}, nil, time.Time{}},
		{"scan with nothing held", []scannerdb.Run{{StartedAt: t0, Outcome: "ok", Held: intp(0)}}, intp(0), t0},
		{"dropped runs are skipped", []scannerdb.Run{
			{StartedAt: t0.Add(2 * time.Hour), Outcome: "dropped_backpressure"},
			{StartedAt: t0.Add(time.Hour), Outcome: "ok"}, // NULL held: skipped
			{StartedAt: t0, Outcome: "error", Held: intp(7)},
		}, intp(7), t0},
		{"newest scan wins", []scannerdb.Run{
			{StartedAt: t0.Add(time.Hour), Outcome: "ok", Held: intp(2)},
			{StartedAt: t0, Outcome: "ok", Held: intp(7)},
		}, intp(2), t0.Add(time.Hour)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, at := backlog(tt.runs)
			if (got == nil) != (tt.want == nil) || got != nil && *got != *tt.want || !at.Equal(tt.at) {
				t.Errorf("backlog = %v %v, want %v %v", got, at, tt.want, tt.at)
			}
		})
	}
}

func TestScannerInfoFillsHeldFacts(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	st := &fakeScannerStore{now: now, jobs: map[string]state.Job{}}
	db := fakeScannerDB{
		runs: []scannerdb.Run{
			{ID: 3, StartedAt: now.Add(-time.Hour), Outcome: "dropped_backpressure"},
			{ID: 2, StartedAt: now.Add(-2 * time.Hour), Outcome: "ok", Created: intp(2), Held: intp(4), Found: 6, Filed: 2},
		},
		fnds: []scannerdb.Finding{
			{Fingerprint: "b", Issue: 7, Status: scannerdb.StatusOpen},
			{Fingerprint: "c", Issue: 9, Status: scannerdb.StatusOpen}, // issue not open now
		},
	}
	src := newTestScannerSource(st, db)
	src.scope = func(context.Context, string) scannerScope { return scannerScope{Open: 5, MaxOpen: 5} }
	f, rows, _, err := src.Scanner(t.Context(), "cve")
	if err != nil {
		t.Fatal(err)
	}
	if f.HeldRuns != 1 || f.Created7d != 2 || f.Backlog == nil || *f.Backlog != 4 || f.OpenFindings != 1 || f.Open != 5 || f.MaxOpen != 5 {
		t.Errorf("facts = %+v", f)
	}
	if rows[1].Held != 4 || rows[0].Held != 0 {
		t.Errorf("held per run = %d, %d", rows[0].Held, rows[1].Held)
	}
}

func TestScannerFactsLastFailTail(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	st := &fakeScannerStore{now: now, jobs: map[string]state.Job{}}
	add := func(id, text string, redacted, unredacted bool) {
		lp := filepath.Join(dir, "scanner-cve-"+id+".log")
		h, _ := json.Marshal(executor.Handle{JobID: id, LogPath: lp})
		st.jobs[id] = state.Job{ID: id, Stage: "scanner", Role: "cve", Status: state.StatusFailed, Handle: h}
		if text != "" {
			_ = os.WriteFile(lp, []byte(text), 0o600)
		}
		if redacted {
			_ = os.WriteFile(lp+scanner.RedactedSuffix, nil, 0o600)
		}
		if unredacted {
			_ = os.WriteFile(lp+scanner.UnredactedSuffix, nil, 0o600)
		}
	}
	add("JRED", "a\nb\nc\nd\ne\nf\n", true, false)
	add("JFLAG", "flagged-text\n", true, true)
	add("JRAW", "raw-text\n", false, false)
	add("JGONE", "", false, false)
	run := func(id string) []scannerdb.Run {
		return []scannerdb.Run{
			{ID: 2, StartedAt: now, Outcome: "ok"},
			{ID: 1, StartedAt: now.Add(-time.Hour), Outcome: "scan_failed", JobID: id},
		}
	}
	for _, c := range []struct {
		id   string
		tail string
		log  string
	}{
		{"JRED", "b|c|d|e|f", "scanner-cve-JRED.log"},
		{"JFLAG", "", "scanner-cve-JFLAG.log"},
		{"JRAW", "", "scanner-cve-JRAW.log"},
		{"JGONE", "", "scanner-cve-JGONE.log"},
	} {
		f, _, _, err := newTestScannerSource(st, fakeScannerDB{runs: run(c.id)}).Scanner(t.Context(), "cve")
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(f.LastFailTail, "|"); got != c.tail || f.LastFailLog != c.log {
			t.Errorf("%s: log %q tail %q", c.id, f.LastFailLog, got)
		}
	}
}
