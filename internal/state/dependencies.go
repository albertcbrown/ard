package state

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Dep states in issue_deps.
const (
	DepAdded   = "added"
	DepRemoved = "removed"
)

// Dep is one link ard set (or saw a person remove): issue is blocked by blocker.
type Dep struct {
	Issue, Blocker int
	Kind, Why      string
	State          string // DepAdded or DepRemoved
}

// RecordDepAdded stores that ard added the link. A pair a person removed stays removed.
func (s *Store) RecordDepAdded(ctx context.Context, d Dep) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO issue_deps(issue, blocker, kind, why, state, updated_at)
		VALUES(?,?,?,?,'added',?)
		ON CONFLICT(issue, blocker) DO UPDATE SET kind = excluded.kind, why = excluded.why,
		state = 'added', updated_at = excluded.updated_at WHERE issue_deps.state <> 'removed'`,
		d.Issue, d.Blocker, d.Kind, d.Why, time.Now().Unix())
	if err != nil {
		return fmt.Errorf("record dep %d<-%d: %w", d.Issue, d.Blocker, err)
	}
	return nil
}

// MarkDepRemoved remembers that the link was removed, so it is never re-added.
func (s *Store) MarkDepRemoved(ctx context.Context, issue, blocker int) error {
	_, err := s.db.ExecContext(ctx, `UPDATE issue_deps SET state = 'removed', updated_at = ?
		WHERE issue = ? AND blocker = ?`, time.Now().Unix(), issue, blocker)
	if err != nil {
		return fmt.Errorf("mark dep removed %d<-%d: %w", issue, blocker, err)
	}
	return nil
}

// DepsOf returns the rows of issue, ordered by blocker.
func (s *Store) DepsOf(ctx context.Context, issue int) ([]Dep, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT issue, blocker, kind, why, state FROM issue_deps
		WHERE issue = ? ORDER BY blocker`, issue)
	if err != nil {
		return nil, fmt.Errorf("deps of %d: %w", issue, err)
	}
	defer func() { _ = rows.Close() }()
	var out []Dep
	for rows.Next() {
		var d Dep
		if err := rows.Scan(&d.Issue, &d.Blocker, &d.Kind, &d.Why, &d.State); err != nil {
			return nil, fmt.Errorf("deps of %d: %w", issue, err)
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// DepComment returns the body of the last dependency comment posted on issue.
func (s *Store) DepComment(ctx context.Context, issue int) (body string, ok bool, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT body FROM dep_comments WHERE issue = ?`, issue).Scan(&body)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("dep comment %d: %w", issue, err)
	}
	return body, true, nil
}

// PutDepComment records the body of the dependency comment posted on issue.
func (s *Store) PutDepComment(ctx context.Context, issue int, body string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO dep_comments(issue, body, posted_at) VALUES(?,?,?)
		ON CONFLICT(issue) DO UPDATE SET body = excluded.body, posted_at = excluded.posted_at`,
		issue, body, time.Now().Unix())
	if err != nil {
		return fmt.Errorf("put dep comment %d: %w", issue, err)
	}
	return nil
}
