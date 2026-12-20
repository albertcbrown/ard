package scannerdb

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/albertcbrown/ard/internal/state/sqlitex"
)

var update = flag.Bool("update", false, "rewrite golden files")

var t0 = time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)

func tctx(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func newDB(t *testing.T) *DB {
	t.Helper()
	d, err := Open(tctx(t), t.TempDir(), "cve", Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := d.Close(); err != nil {
			t.Errorf("close: %v", err)
		}
	})
	return d
}

func fnd(fp string, issue int, first time.Time) Finding {
	return Finding{Fingerprint: fp, Issue: issue, Status: StatusOpen, Severity: "high", Group: "g", FirstSeen: first, LastSeen: first, LastSHA: "abc"}
}

func TestGoldenSchema(t *testing.T) {
	ctx := tctx(t)
	d := newDB(t)
	rows, err := d.db.QueryContext(ctx, `SELECT sql FROM sqlite_master WHERE sql IS NOT NULL ORDER BY type, name`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var b strings.Builder
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		b.WriteString(s + ";\n")
	}
	if *update {
		if err := os.WriteFile("testdata/schema.golden", []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile("testdata/schema.golden")
	if err != nil {
		t.Fatal(err)
	}
	if b.String() != string(want) {
		t.Errorf("schema changed; add a new migration instead of editing a released one (or run -update)\n%s", b.String())
	}
}

func TestPath(t *testing.T) {
	for name, ok := range map[string]bool{"cve": true, "stale-2": true, "": false, "../x": false, "a/b": false, "Cve": false, "_controller": false, ".x": false} {
		_, err := Path("/d", name)
		if (err == nil) != ok {
			t.Errorf("Path(%q) err = %v", name, err)
		}
	}
}

func TestName(t *testing.T) {
	if got := newDB(t).Name(); got != "cve" {
		t.Errorf("Name() = %q, want %q", got, "cve")
	}
	d, err := Open(tctx(t), t.TempDir(), "stale-2", Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = d.Close() }()
	if got := d.Name(); got != "stale-2" {
		t.Errorf("Name() = %q, want %q", got, "stale-2")
	}
}

func TestApply(t *testing.T) {
	ctx := tctx(t)
	d := newDB(t)
	if err := d.Apply(ctx, Batch{PutFindings: []Finding{fnd("a", 1, t0), fnd("b", -3, t0)}}); err != nil {
		t.Fatal(err)
	}
	// upsert keeps first_seen
	up := fnd("a", 2, t0.Add(time.Hour))
	up.Severity = "low"
	if err := d.Apply(ctx, Batch{PutFindings: []Finding{up}}); err != nil {
		t.Fatal(err)
	}
	got, err := d.Finding(ctx, "a")
	if err != nil || !got.FirstSeen.Equal(t0) || !got.LastSeen.Equal(t0.Add(time.Hour)) || got.Issue != 2 || got.Severity != "low" {
		t.Errorf("a = %+v err=%v", got, err)
	}
	if fs, _ := d.FindingsForIssue(ctx, -3); len(fs) != 1 || fs[0].Fingerprint != "b" {
		t.Errorf("negative issue: %+v", fs)
	}
	// invalid row rejects the whole batch
	for name, bad := range map[string]Finding{
		"empty fp":   fnd("", 1, t0),
		"no seen":    {Fingerprint: "z", Status: StatusOpen},
		"bad status": {Fingerprint: "z", Status: "weird", FirstSeen: t0, LastSeen: t0},
	} {
		err := d.Apply(ctx, Batch{DeleteFindings: []string{"a"}, PutFindings: []Finding{fnd("new", 9, t0), bad}})
		if err == nil {
			t.Errorf("%s: want error", name)
		}
	}
	if all, _ := d.Findings(ctx); len(all) != 2 {
		t.Errorf("findings after rejected batches = %+v", all)
	}
	// delete
	if err := d.Apply(ctx, Batch{DeleteFindings: []string{"a"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Finding(ctx, "a"); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v", err)
	}
}

func TestSuppressions(t *testing.T) {
	ctx := tctx(t)
	d := newDB(t)
	expired := Suppression{Fingerprint: "s", Until: t0.Add(-time.Hour), Severity: "high", Issue: 4, Reason: "stale"}
	if err := d.Apply(ctx, Batch{PutSuppressions: []Suppression{expired}}); err != nil {
		t.Fatal(err)
	}
	got, err := d.Suppression(ctx, "s")
	if err != nil || got != expired {
		t.Errorf("got %+v err=%v", got, err)
	}
	if all, _ := d.Suppressions(ctx); len(all) != 1 {
		t.Errorf("all = %+v", all)
	}
	if err := d.Apply(ctx, Batch{PutSuppressions: []Suppression{{Fingerprint: "x"}}}); err == nil {
		t.Error("zero until accepted")
	}
	if err := d.Apply(ctx, Batch{DeleteSuppressions: []string{"s"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Suppression(ctx, "s"); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v", err)
	}
}

func TestReplaceKeepsRunsAndMeta(t *testing.T) {
	ctx := tctx(t)
	d := newDB(t)
	_ = d.Apply(ctx, Batch{PutFindings: []Finding{fnd("a", 1, t0)}, PutSuppressions: []Suppression{{Fingerprint: "s", Until: t0}}})
	_, _ = d.RecordRun(ctx, Run{StartedAt: t0, Outcome: "ok"})
	_ = d.SetMeta(ctx, "k", "v")
	if err := d.Replace(ctx, []Finding{fnd("n", 2, t0)}, nil); err != nil {
		t.Fatal(err)
	}
	fs, _ := d.Findings(ctx)
	ss, _ := d.Suppressions(ctx)
	if len(fs) != 1 || fs[0].Fingerprint != "n" || len(ss) != 0 {
		t.Errorf("fs=%+v ss=%+v", fs, ss)
	}
	if _, err := d.LastRun(ctx); err != nil {
		t.Errorf("run lost: %v", err)
	}
	if v, _ := d.Meta(ctx, "k"); v != "v" {
		t.Errorf("meta = %q", v)
	}
	if err := d.Replace(ctx, nil, nil); err != nil {
		t.Fatal(err)
	}
	if fs, _ := d.Findings(ctx); len(fs) != 0 {
		t.Errorf("fs = %+v", fs)
	}
	if err := d.Replace(ctx, []Finding{{Fingerprint: "bad"}}, nil); err == nil {
		t.Error("invalid replace accepted")
	}
}

func TestRuns(t *testing.T) {
	ctx := tctx(t)
	d := newDB(t)
	if _, err := d.LastRun(ctx); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
	if _, err := d.RecordRun(ctx, Run{StartedAt: t0.Add(time.Hour), Outcome: "ok", Found: 3}); err != nil {
		t.Fatal(err)
	}
	id2, _ := d.RecordRun(ctx, Run{StartedAt: t0, FinishedAt: t0.Add(time.Minute), SHA: "s", Outcome: "timeout"})
	got, err := d.LastRun(ctx)
	if err != nil || got.Found != 3 || got.Outcome != "ok" || got.ID == id2 {
		t.Errorf("last = %+v err=%v", got, err)
	}
	id3, _ := d.RecordRun(ctx, Run{StartedAt: t0.Add(time.Hour), Outcome: "error"})
	if got, _ := d.LastRun(ctx); got.ID != id3 {
		t.Errorf("tie should pick latest id: %+v", got)
	}
	if _, err := d.RecordRun(ctx, Run{StartedAt: t0, Outcome: "weird"}); err == nil {
		t.Error("bad outcome accepted")
	}
	if _, err := d.Meta(ctx, "nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v", err)
	}
}

func rawFindings(t *testing.T, path string) []string {
	t.Helper()
	db, err := sqlitex.Open(tctx(t), path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	rows, err := db.QueryContext(tctx(t), `SELECT fingerprint || ':' || issue FROM findings ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var s string
		_ = rows.Scan(&s)
		out = append(out, s)
	}
	return out
}

func TestIsolation(t *testing.T) {
	ctx := tctx(t)
	dir := t.TempDir()
	r := NewRegistry(dir, Options{})
	cve, err := r.Get(ctx, "cve")
	if err != nil {
		t.Fatal(err)
	}
	lint, _ := r.Get(ctx, "lint")
	if again, _ := r.Get(ctx, "cve"); again != cve {
		t.Error("Get returned a different handle")
	}
	_ = cve.Apply(ctx, Batch{PutFindings: []Finding{fnd("fp", 1, t0)}})
	_ = lint.Apply(ctx, Batch{PutFindings: []Finding{fnd("fp", 2, t0)}})
	if got := rawFindings(t, filepath.Join(dir, "cve.db")); len(got) != 1 || got[0] != "fp:1" {
		t.Errorf("cve.db = %v", got)
	}
	if got := rawFindings(t, filepath.Join(dir, "lint.db")); len(got) != 1 || got[0] != "fp:2" {
		t.Errorf("lint.db = %v", got)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Errorf("second Close: %v", err)
	}
	if _, err := r.Get(ctx, "cve"); err == nil {
		t.Error("Get after Close succeeded")
	}
	for _, suf := range []string{"", "-wal", "-shm"} {
		_ = os.Remove(filepath.Join(dir, "cve.db"+suf))
	}
	r2 := NewRegistry(dir, Options{})
	defer func() { _ = r2.Close() }()
	cve2, err := r2.Get(ctx, "cve")
	if err != nil {
		t.Fatal(err)
	}
	if fs, _ := cve2.Findings(ctx); len(fs) != 0 {
		t.Errorf("recreated cve.db not empty: %+v", fs)
	}
	lint2, _ := r2.Get(ctx, "lint")
	if fs, _ := lint2.Findings(ctx); len(fs) != 1 || fs[0].Issue != 2 {
		t.Errorf("lint.db damaged: %+v", fs)
	}
}

func TestConcurrentWrites(t *testing.T) {
	ctx := tctx(t)
	dir := t.TempDir()
	r := NewRegistry(dir, Options{})
	defer func() { _ = r.Close() }()
	cve, _ := r.Get(ctx, "cve")
	lint, _ := r.Get(ctx, "lint")
	other, err := Open(ctx, dir, "cve", Options{}) // second process stand-in (rebuild-state)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = other.Close() }()

	var wg sync.WaitGroup
	errs := make(chan error, 8)
	write := func(d *DB, prefix string, n int) {
		defer wg.Done()
		for i := 0; i < n; i++ {
			if err := d.Apply(ctx, Batch{PutFindings: []Finding{fnd(fmt.Sprintf("%s-%d", prefix, i), i+1, t0)}}); err != nil {
				errs <- err
				return
			}
		}
	}
	wg.Add(4)
	go write(cve, "c1", 100)
	go write(cve, "c2", 100)
	go write(lint, "l1", 100)
	go write(other, "o", 100)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	if fs, _ := cve.Findings(ctx); len(fs) != 300 {
		t.Errorf("cve findings = %d, want 300", len(fs))
	}
	if fs, _ := lint.Findings(ctx); len(fs) != 100 {
		t.Errorf("lint findings = %d, want 100", len(fs))
	}
}

func TestConcurrentOpenNewFile(t *testing.T) {
	ctx := tctx(t)
	dir := t.TempDir()
	var wg sync.WaitGroup
	errs := make(chan error, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			d, err := Open(ctx, dir, "cve", Options{})
			if err != nil {
				errs <- err
				return
			}
			_ = d.Close()
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

func TestGoneStatusAndPipelineOutcomes(t *testing.T) {
	ctx := tctx(t)
	d := newDB(t)
	g := fnd("a", 1, t0)
	g.Status = StatusGone
	if err := d.Apply(ctx, Batch{PutFindings: []Finding{g}}); err != nil {
		t.Fatal(err)
	}
	if got, err := d.Finding(ctx, "a"); err != nil || got.Status != StatusGone {
		t.Errorf("got %+v, %v", got, err)
	}
	for _, o := range []string{"ok", "dropped", "dropped_backpressure", "dropped_global_cap", "scan_failed", "timeout", "error"} {
		if _, err := d.RecordRun(ctx, Run{StartedAt: t0, Outcome: o}); err != nil {
			t.Errorf("outcome %q rejected: %v", o, err)
		}
	}
}

func TestUpgradeFromV1KeepsData(t *testing.T) {
	ctx := tctx(t)
	dir := t.TempDir()
	path, err := Path(dir, "cve")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := sqlitex.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	v1, err := migrationsFS.ReadFile("migrations/0001_init.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sqlitex.Migrate(ctx, raw, fstest.MapFS{"0001_init.sql": {Data: v1}}, t0); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO findings VALUES('a',1,'open','high','g',100,200,'sha1')`,
		`INSERT INTO findings VALUES('b',2,'fixed','low','',100,150,NULL)`,
		`INSERT INTO findings VALUES('c',-3,'open','low','',100,150,NULL)`,
		`INSERT INTO suppressions VALUES('s',999,'high',4,'stale')`,
		`INSERT INTO runs(started_at, finished_at, sha, outcome, found, filed, closed) VALUES(300,310,'sha1','dropped',7,2,1)`,
		`INSERT INTO runs(started_at, outcome) VALUES(400,'ok')`,
		`INSERT INTO meta VALUES('k','v')`,
	} {
		if _, err := raw.ExecContext(ctx, q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	_ = raw.Close()

	d, err := Open(ctx, dir, "cve", Options{})
	if err != nil {
		t.Fatalf("upgrade: %v", err)
	}
	defer func() { _ = d.Close() }()
	fs, err := d.Findings(ctx)
	if err != nil || len(fs) != 3 {
		t.Fatalf("findings = %+v, %v", fs, err)
	}
	a, _ := d.Finding(ctx, "a")
	if a.Issue != 1 || a.Status != StatusOpen || a.Severity != "high" || a.Group != "g" || a.LastSHA != "sha1" || a.LastSeen.Unix() != 200 {
		t.Errorf("a = %+v", a)
	}
	if b, _ := d.Finding(ctx, "b"); b.Status != StatusFixed || b.Issue != 2 {
		t.Errorf("b = %+v", b)
	}
	if s, err := d.Suppression(ctx, "s"); err != nil || s.Issue != 4 || s.Reason != "stale" {
		t.Errorf("s = %+v, %v", s, err)
	}
	if v, _ := d.Meta(ctx, "k"); v != "v" {
		t.Errorf("meta = %q", v)
	}
	// The old 'dropped' run survived; the newest run is the 'ok' one.
	if r, err := d.LastRun(ctx); err != nil || r.Outcome != "ok" {
		t.Errorf("last run = %+v, %v", r, err)
	}
	var found, filed, closed int
	if err := d.db.QueryRowContext(ctx, `SELECT found, filed, closed FROM runs WHERE outcome = 'dropped'`).Scan(&found, &filed, &closed); err != nil || found != 7 || filed != 2 || closed != 1 {
		t.Errorf("dropped run = %d %d %d, %v", found, filed, closed, err)
	}
	// Rows recorded before migration 0004 read back with NULL counts.
	if rs, err := d.Runs(ctx, 10); err != nil || len(rs) != 2 || rs[0].Created != nil || rs[0].Held != nil || rs[1].Created != nil || rs[1].Held != nil {
		t.Errorf("old runs = %+v, %v", rs, err)
	}
	// The widened constraints are live, and the index is back.
	g := fnd("d", 5, t0)
	g.Status = StatusGone
	if err := d.Apply(ctx, Batch{PutFindings: []Finding{g}}); err != nil {
		t.Errorf("gone rejected after upgrade: %v", err)
	}
	if fs, _ := d.FindingsForIssue(ctx, 1); len(fs) != 1 {
		t.Errorf("by issue = %+v", fs)
	}
}

func TestRunsListAndJobID(t *testing.T) {
	db := newDB(t)
	ctx := tctx(t)
	t0 := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	for i, r := range []Run{
		{StartedAt: t0, Outcome: "ok"},
		{StartedAt: t0.Add(time.Hour), Outcome: "scan_failed", JobID: "J1"},
		{StartedAt: t0.Add(time.Hour), Outcome: "ok", JobID: "J2"}, // ties with the run above: higher id first
	} {
		if _, err := db.RecordRun(ctx, r); err != nil {
			t.Fatalf("record %d: %v", i, err)
		}
	}
	runs, err := db.Runs(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 3 || runs[0].JobID != "J2" || runs[1].JobID != "J1" || runs[2].JobID != "" {
		t.Fatalf("runs = %+v", runs)
	}
	if runs, _ = db.Runs(ctx, 1); len(runs) != 1 || runs[0].JobID != "J2" {
		t.Errorf("limit 1 = %+v", runs)
	}
	if runs, _ = db.Runs(ctx, -5); len(runs) != 1 {
		t.Errorf("limit clamp = %d rows", len(runs))
	}
	last, err := db.LastRun(ctx)
	if err != nil || last.JobID != "J2" {
		t.Errorf("last = %+v, %v", last, err)
	}
}

func TestRunCountsRoundTrip(t *testing.T) {
	db := newDB(t)
	ctx := tctx(t)
	one, two := 1, 2
	for _, r := range []Run{
		{StartedAt: t0, Outcome: "ok", Created: &one, Held: &two},
		{StartedAt: t0.Add(time.Hour), Outcome: "dropped_backpressure"},
	} {
		if _, err := db.RecordRun(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	runs, err := db.Runs(ctx, 10)
	if err != nil || len(runs) != 2 {
		t.Fatalf("runs = %+v, %v", runs, err)
	}
	if runs[0].Created != nil || runs[0].Held != nil {
		t.Errorf("dropped run = %+v, want NULL counts", runs[0])
	}
	if runs[1].Created == nil || *runs[1].Created != 1 || runs[1].Held == nil || *runs[1].Held != 2 {
		t.Errorf("ok run = %+v", runs[1])
	}
}
