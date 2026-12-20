package scannerdb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/albertcbrown/ard/internal/state/sqlitex"
)

// Run is one scanner execution.
type Run struct {
	ID                    int64
	StartedAt, FinishedAt time.Time
	SHA, Outcome          string
	JobID                 string // controller job that ran the scan; empty when none
	Found, Filed, Closed  int
	// Created is the issues the run opened and Held the findings it found but
	// could not file for lack of budget. Nil when unknown (old rows, or a run
	// that never reached grouping).
	Created, Held *int
}

func nullInt(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}

func intPtr(n sql.NullInt64) *int {
	if !n.Valid {
		return nil
	}
	v := int(n.Int64)
	return &v
}

// RecordRun inserts r and returns its id. Outcome must be one the runs table allows (see migration 0002).
func (d *DB) RecordRun(ctx context.Context, r Run) (int64, error) {
	if r.StartedAt.IsZero() {
		return 0, fmt.Errorf("scanner %s record run: started_at is required", d.name)
	}
	var sha any
	if r.SHA != "" {
		sha = r.SHA
	}
	var jobID any
	if r.JobID != "" {
		jobID = r.JobID
	}
	res, err := d.db.ExecContext(ctx, `INSERT INTO runs(started_at, finished_at, sha, outcome, found, filed, closed, job_id, created, held)
		VALUES(?,?,?,?,?,?,?,?,?,?)`, r.StartedAt.Unix(), sqlitex.ToUnix(r.FinishedAt), sha, r.Outcome, r.Found, r.Filed, r.Closed, jobID, nullInt(r.Created), nullInt(r.Held))
	if err != nil {
		return 0, fmt.Errorf("scanner %s record run: %w", d.name, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("scanner %s record run: %w", d.name, err)
	}
	return id, nil
}

const runCols = `id, started_at, finished_at, sha, outcome, found, filed, closed, job_id, created, held`

type rowScanner interface{ Scan(dest ...any) error }

func scanRun(sc rowScanner) (Run, error) {
	var r Run
	var started int64
	var fin sql.NullInt64
	var sha, job sql.NullString
	var created, held sql.NullInt64
	if err := sc.Scan(&r.ID, &started, &fin, &sha, &r.Outcome, &r.Found, &r.Filed, &r.Closed, &job, &created, &held); err != nil {
		return Run{}, err
	}
	r.StartedAt, r.FinishedAt, r.SHA, r.JobID = time.Unix(started, 0).UTC(), sqlitex.FromUnix(fin), sha.String, job.String
	r.Created, r.Held = intPtr(created), intPtr(held)
	return r, nil
}

// LastRun returns the run with the latest started_at (then id), or ErrNotFound.
func (d *DB) LastRun(ctx context.Context) (Run, error) {
	r, err := scanRun(d.db.QueryRowContext(ctx, `SELECT `+runCols+` FROM runs ORDER BY started_at DESC, id DESC LIMIT 1`))
	if errors.Is(err, sql.ErrNoRows) {
		return Run{}, fmt.Errorf("scanner %s last run: %w", d.name, ErrNotFound)
	}
	if err != nil {
		return Run{}, fmt.Errorf("scanner %s last run: %w", d.name, err)
	}
	return r, nil
}

// Runs returns up to limit runs, newest first (started_at, then id). limit is
// clamped to 1..500.
func (d *DB) Runs(ctx context.Context, limit int) ([]Run, error) {
	limit = min(max(limit, 1), 500)
	rows, err := d.db.QueryContext(ctx, `SELECT `+runCols+` FROM runs ORDER BY started_at DESC, id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("scanner %s runs: %w", d.name, err)
	}
	defer func() { _ = rows.Close() }()
	var out []Run
	for rows.Next() {
		r, err := scanRun(rows)
		if err != nil {
			return nil, fmt.Errorf("scanner %s runs: %w", d.name, err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("scanner %s runs: %w", d.name, err)
	}
	return out, nil
}
