package servecmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/executor"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/mirror"
	"github.com/albertcbrown/ard/internal/scanner"
	"github.com/albertcbrown/ard/internal/snapshot"
	"github.com/albertcbrown/ard/internal/state"
	"github.com/albertcbrown/ard/internal/state/scannerdb"
	"github.com/albertcbrown/ard/internal/ui"
)

// scannerRunLimit is how many runs the scanner page lists.
const scannerRunLimit = 100

// scannerStore is the slice of state.Store the scanner page reads.
type scannerStore interface {
	Job(ctx context.Context, id string) (state.Job, error)
	JobUsage(ctx context.Context, jobID string) (state.JobUsage, error)
	ScannerJobs(ctx context.Context, role string, limit int) ([]state.Job, error)
	SpendSince(ctx context.Context, from time.Time) (map[state.RoleKey]state.Spend, state.Spend, error)
}

// scannerRuns is the slice of a scanner's database the page reads.
type scannerRuns interface {
	Runs(ctx context.Context, limit int) ([]scannerdb.Run, error)
	Findings(ctx context.Context) ([]scannerdb.Finding, error)
	Meta(ctx context.Context, key string) (string, error)
}

// scannerInfoSource implements ui.ScannerSource. Its log reads are fail
// closed: a running run reads only the controller-written <log>.tail, a
// finished run reads the log only when the controller marked it redacted and
// did not mark it unredacted. It never opens the raw log of a running job.
type scannerInfoSource struct {
	store  scannerStore
	db     func(ctx context.Context, name string) (scannerRuns, error)
	titles func() map[int]string
	now    func() time.Time
	// scope reports the scanner's open-issue count against its limits
	// (optional).
	scope func(ctx context.Context, name string) scannerScope
}

// scannerScope is a scanner's open issues against max_open, and all scanners'
// open issues against global_max_open.
type scannerScope struct {
	Open, MaxOpen, GlobalOpen, GlobalMax int
}

// mirrorScope counts open scanner issues in the mirror (not PRs), plus the
// scanner's synthetic open issues under dry-run.
func mirrorScope(m *mirror.Mirror, cfg func() *config.Resolved, dry bool, reg *scannerdb.Registry) func(context.Context, string) scannerScope {
	return func(ctx context.Context, name string) scannerScope {
		c := cfg()
		if m == nil || c == nil {
			return scannerScope{}
		}
		counts := map[string]int{}
		for _, it := range m.Open() {
			if it.IsPR || it.State != "open" {
				continue
			}
			for _, l := range it.Labels {
				counts[l]++
			}
		}
		var sc scannerScope
		sc.GlobalMax = c.GlobalMaxOpen
		for _, r := range c.RolesOf(config.KindScanner) {
			n := counts[labels.Scanner(r.Name)]
			if r.Name == name {
				sc.MaxOpen = r.MaxOpen
				if dry && reg != nil {
					if db, err := reg.Get(ctx, name); err == nil {
						if k, err := scanner.SyntheticOpen(ctx, db); err == nil {
							n += k
						}
					}
				}
				sc.Open = n
			}
			sc.GlobalOpen += n
		}
		return sc
	}
}

func newScannerInfoSource(store scannerStore, reg *scannerdb.Registry, titles func() map[int]string, scope func(context.Context, string) scannerScope) *scannerInfoSource {
	return &scannerInfoSource{store: store, titles: titles, scope: scope, now: time.Now,
		db: func(ctx context.Context, name string) (scannerRuns, error) {
			if reg == nil {
				return nil, errors.New("scanner state is not available")
			}
			return reg.Get(ctx, name)
		}}
}

// uiSources is what the UI gets: the job page and the scanner page sources.
type uiSources struct {
	*jobInfoSource
	*scannerInfoSource
	*agentLogSource
	*relatedSource
	*starterSource
	*operatorFeed
}

func runKey(r scannerdb.Run) string {
	if r.JobID != "" {
		return r.JobID
	}
	return "run-" + strconv.FormatInt(r.ID, 10)
}

func (s *scannerInfoSource) Scanner(ctx context.Context, name string) (ui.ScannerFacts, []ui.ScannerRunRow, []ui.ScannerIssueRow, error) {
	db, err := s.db(ctx, name)
	if err != nil {
		return ui.ScannerFacts{}, nil, nil, fmt.Errorf("open scanner state: %w", err)
	}
	runs, err := db.Runs(ctx, scannerRunLimit)
	if err != nil {
		return ui.ScannerFacts{}, nil, nil, err
	}
	jobs, err := s.store.ScannerJobs(ctx, name, scannerRunLimit)
	if err != nil {
		return ui.ScannerFacts{}, nil, nil, err
	}
	byID := map[string]state.Job{}
	for _, j := range jobs {
		byID[j.ID] = j
	}
	cost := func(id string) *float64 {
		if id == "" {
			return nil
		}
		if j, ok := byID[id]; ok && j.CostUSD != nil {
			return j.CostUSD
		}
		if u, err := s.store.JobUsage(ctx, id); err == nil {
			return u.CostUSD
		}
		return nil
	}
	var rows []ui.ScannerRunRow
	linked := map[string]bool{}
	for _, r := range runs {
		linked[r.JobID] = true
		rows = append(rows, ui.ScannerRunRow{Key: runKey(r), Start: r.StartedAt, End: r.FinishedAt, Outcome: r.Outcome,
			SHA: r.SHA, Found: r.Found, Filed: r.Filed, Closed: r.Closed, CostUSD: cost(r.JobID), Held: deref(r.Held)})
	}
	// Jobs with no run row: the one still running, and scans that stopped
	// before a run was recorded (a usage limit, for one).
	for _, j := range jobs {
		if linked[j.ID] {
			continue
		}
		row := ui.ScannerRunRow{Key: j.ID, Start: j.CreatedAt, End: j.EndedAt, Outcome: string(j.Status), CostUSD: cost(j.ID)}
		if j.Status == state.StatusRunning {
			row.Running, row.Outcome = true, "running"
		}
		rows = append(rows, row)
	}
	sort.SliceStable(rows, func(a, b int) bool { return rows[a].Start.After(rows[b].Start) })

	f := ui.ScannerFacts{Name: name}
	h := scanner.ReadHealth(ctx, db)
	f.Failing, f.LastOK, f.LastError = h.Failing, h.LastOK, h.LastError
	if len(runs) > 0 {
		f.LastRun, f.LastOutcome, f.LastSHA = runs[0].StartedAt, runs[0].Outcome, runs[0].SHA
	}
	s.lastFail(ctx, runs, &f)
	now := s.now()
	f.HeldRuns, f.HeldSince, f.GlobalCap = heldStreak(runs)
	f.Created7d, f.Created30d = createdWindows(runs, now)
	f.Backlog, f.BacklogAt = backlog(runs)
	if s.scope != nil {
		sc := s.scope(ctx, name)
		f.Open, f.MaxOpen, f.GlobalOpen, f.GlobalMax = sc.Open, sc.MaxOpen, sc.GlobalOpen, sc.GlobalMax
	}
	key := state.RoleKey{Stage: "scanner", Role: name}
	var seen bool
	for _, w := range []struct {
		d   time.Duration
		dst **float64
	}{{24 * time.Hour, &f.Spend24h}, {7 * 24 * time.Hour, &f.Spend7d}, {30 * 24 * time.Hour, &f.Spend30d}} {
		per, _, err := s.store.SpendSince(ctx, now.Add(-w.d))
		if err != nil {
			return ui.ScannerFacts{}, nil, nil, err
		}
		sp, ok := per[key]
		seen = seen || ok
		v := sp.USD
		if ok && sp.Unpriced > 0 {
			*w.dst = nil // an unpriced step makes the total unknown
		} else {
			*w.dst = &v
		}
	}
	if !seen {
		f.Spend24h, f.Spend7d, f.Spend30d = nil, nil, nil
		f.SpendNote = "n/a (no LLM usage)"
	}

	var titles map[int]string
	if s.titles != nil {
		titles = s.titles()
	}
	fs, err := db.Findings(ctx)
	if err != nil {
		return ui.ScannerFacts{}, nil, nil, err
	}
	byIssue := map[int]*ui.ScannerIssueRow{}
	for _, fd := range fs {
		if _, open := titles[fd.Issue]; open && fd.Status == scannerdb.StatusOpen {
			f.OpenFindings++
		}
		r := byIssue[fd.Issue]
		if r == nil {
			r = &ui.ScannerIssueRow{Issue: fd.Issue, Title: titles[fd.Issue]}
			byIssue[fd.Issue] = r
		}
		r.Findings++
		r.Open = r.Open || fd.Status == scannerdb.StatusOpen
		if fd.LastSeen.After(r.LastSeen) {
			r.LastSeen = fd.LastSeen
		}
	}
	var issues []ui.ScannerIssueRow
	for _, r := range byIssue {
		issues = append(issues, *r)
	}
	sort.Slice(issues, func(a, b int) bool {
		x, y := issues[a], issues[b]
		if x.Open != y.Open {
			return x.Open
		}
		if !x.LastSeen.Equal(y.LastSeen) {
			return x.LastSeen.After(y.LastSeen)
		}
		return x.Issue > y.Issue
	})
	return f, rows, issues, nil
}

// lastFail fills the log name and redacted tail of the newest failed run
// (scan_failed or timeout). Any problem leaves the facts empty.
func (s *scannerInfoSource) lastFail(ctx context.Context, runs []scannerdb.Run, f *ui.ScannerFacts) {
	for _, r := range runs {
		if r.Outcome != scanner.OutcomeScanFailed && r.Outcome != scanner.OutcomeTimeout {
			continue
		}
		if r.JobID == "" {
			return
		}
		j, err := s.store.Job(ctx, r.JobID)
		if err != nil || j.Status == state.StatusRunning || len(j.Handle) == 0 {
			return
		}
		var h executor.Handle
		if json.Unmarshal(j.Handle, &h) != nil || h.LogPath == "" {
			return
		}
		f.LastFailLog = filepath.Base(h.LogPath)
		if tail, ok := scanner.RedactedTail(h.LogPath, 5); ok {
			f.LastFailTail = tail
		}
		return
	}
}

func deref(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

// heldStreak counts the consecutive newest runs held at max_open or the global
// cap (runs are newest first). since is the start of the oldest of them;
// global is true when the newest was held at the global cap.
func heldStreak(runs []scannerdb.Run) (n int, since time.Time, global bool) {
	for i, r := range runs {
		if r.Outcome != scanner.OutcomeBackpressure && r.Outcome != scanner.OutcomeGlobalCap {
			break
		}
		if i == 0 {
			global = r.Outcome == scanner.OutcomeGlobalCap
		}
		n++
		since = r.StartedAt
	}
	return n, since, global
}

// createdWindows sums runs.created over the 7 and 30 days before now; NULL
// counts as 0.
func createdWindows(runs []scannerdb.Run, now time.Time) (d7, d30 int) {
	for _, r := range runs {
		if r.StartedAt.After(now.Add(-30 * 24 * time.Hour)) {
			d30 += deref(r.Created)
			if r.StartedAt.After(now.Add(-7 * 24 * time.Hour)) {
				d7 += deref(r.Created)
			}
		}
	}
	return d7, d30
}

// backlog returns the held count of the newest scanning run that stored one,
// and that run's start. nil: no scan recorded a value.
func backlog(runs []scannerdb.Run) (*int, time.Time) {
	for _, r := range runs {
		switch r.Outcome {
		case scanner.OutcomeOK, scanner.OutcomeError, scanner.OutcomeScanFailed, scanner.OutcomeTimeout:
		default:
			continue
		}
		if r.Held != nil {
			v := *r.Held
			return &v, r.StartedAt
		}
	}
	return nil, time.Time{}
}

func (s *scannerInfoSource) RunLog(ctx context.Context, name, key string) (ui.LogResult, error) {
	if strings.HasPrefix(key, "run-") {
		return ui.LogResult{State: ui.LogNone, Note: "no job for this run"}, nil
	}
	j, err := s.store.Job(ctx, key)
	if err != nil {
		return ui.LogResult{}, fmt.Errorf("load job: %w", err)
	}
	if j.Stage != "scanner" || j.Role != name {
		return ui.LogResult{}, errors.New("job is not a run of this scanner")
	}
	var h executor.Handle
	if len(j.Handle) == 0 || json.Unmarshal(j.Handle, &h) != nil || h.LogPath == "" {
		if j.Status == state.StatusRunning {
			return ui.LogResult{State: ui.LogRunning}, nil
		}
		return ui.LogResult{State: ui.LogNone, Note: "the job started no log"}, nil
	}
	if j.Status == state.StatusRunning {
		c, ok, err := readLogFile(h.LogPath + scanner.TailSuffix)
		if err != nil {
			return ui.LogResult{}, err
		}
		_ = ok // no tail yet: an empty running log
		return ui.LogResult{State: ui.LogRunning, Content: c}, nil
	}
	if !exists(h.LogPath+scanner.RedactedSuffix) || exists(h.LogPath+scanner.UnredactedSuffix) {
		if !exists(h.LogPath) {
			return ui.LogResult{State: ui.LogExpired}, nil
		}
		return ui.LogResult{State: ui.LogWithheld, Note: "not redacted"}, nil
	}
	c, ok, err := readLogFile(h.LogPath)
	if err != nil {
		return ui.LogResult{}, err
	}
	if !ok {
		return ui.LogResult{State: ui.LogExpired}, nil
	}
	return ui.LogResult{State: ui.LogRedacted, Content: c}, nil
}

func exists(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

// readLogFile reads a regular file of at most maxJobFile bytes. ok is false
// when it does not exist.
func readLogFile(p string) (string, bool, error) {
	f, err := os.Open(p)
	if errors.Is(err, os.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	defer func() { _ = f.Close() }()
	st, err := f.Stat()
	if err != nil {
		return "", false, err
	}
	if !st.Mode().IsRegular() {
		return "", false, errors.New("log is not a regular file")
	}
	if st.Size() > maxJobFile {
		return "", false, errors.New("log is larger than 1 MiB; not shown")
	}
	b, err := io.ReadAll(io.LimitReader(f, maxJobFile+1))
	if err != nil {
		return "", false, err
	}
	return string(b), true, nil
}

// issueTitles returns a func that maps open issue numbers to their cached titles.
func issueTitles(c *mirror.Mirror) func() map[int]string {
	return func() map[int]string {
		out := map[int]string{}
		if c == nil {
			return out
		}
		for _, is := range snapshot.IssuesFromMirror(c.Open()) {
			out[is.Number] = is.Title
		}
		return out
	}
}
