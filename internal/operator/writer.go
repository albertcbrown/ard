package operator

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/albertcbrown/ard/internal/state"
)

// File names under the operator data directory.
const (
	FileName    = "events.jsonl"
	RotatedName = "events.jsonl.1"
	// DefaultMaxBytes is the size at which events.jsonl rotates.
	DefaultMaxBytes int64 = 5 << 20
)

// Writer appends records to events.jsonl (mode 0600) and rotates it to
// events.jsonl.1, keeping one. It is not safe for concurrent use.
type Writer struct {
	dir  string
	max  int64
	f    *os.File
	size int64
}

// OpenWriter opens dir/events.jsonl, creating dir (0700) when needed. A
// partial last line, left by a crash, is dropped. It returns the highest
// event_id on file: in the current file, or in the rotated one when the
// current file has none.
func OpenWriter(dir string, maxBytes int64) (*Writer, int64, error) {
	if maxBytes <= 0 {
		maxBytes = DefaultMaxBytes
	}
	if err := state.EnsureDir(dir); err != nil {
		return nil, 0, err
	}
	path := filepath.Join(dir, FileName)
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, 0, fmt.Errorf("open %s: %w", path, err)
	}
	keep, maxID, err := scan(f)
	if err != nil {
		_ = f.Close()
		return nil, 0, err
	}
	if err := f.Truncate(keep); err != nil {
		_ = f.Close()
		return nil, 0, fmt.Errorf("truncate %s: %w", path, err)
	}
	if _, err := f.Seek(keep, io.SeekStart); err != nil {
		_ = f.Close()
		return nil, 0, fmt.Errorf("seek %s: %w", path, err)
	}
	if maxID == 0 {
		if r, err := os.Open(filepath.Join(dir, RotatedName)); err == nil {
			_, maxID, _ = scan(r)
			_ = r.Close()
		}
	}
	return &Writer{dir: dir, max: maxBytes, f: f, size: keep}, maxID, nil
}

// scan returns the length of the complete lines in r and the highest event_id in them.
func scan(r io.Reader) (keep, maxID int64, err error) {
	br := bufio.NewReader(r)
	for {
		line, err := br.ReadBytes('\n')
		if errors.Is(err, io.EOF) {
			return keep, maxID, nil // a last line with no newline is partial
		}
		if err != nil {
			return 0, 0, fmt.Errorf("read events file: %w", err)
		}
		keep += int64(len(line))
		var rec struct {
			EventID int64 `json:"event_id"`
		}
		if json.Unmarshal(bytes.TrimSpace(line), &rec) == nil && rec.EventID > maxID {
			maxID = rec.EventID
		}
	}
}

// Append writes rec as one line, rotating first when the file is full.
func (w *Writer) Append(rec Record) error {
	b, err := json.Marshal(rec)
	if err != nil {
		return fmt.Errorf("encode record: %w", err)
	}
	b = append(b, '\n')
	if w.size > 0 && w.size+int64(len(b)) > w.max {
		if err := w.rotate(); err != nil {
			return &opError{op: "rotate", err: err}
		}
	}
	n, err := w.f.Write(b)
	if err != nil {
		// Drop what was half written so the next line starts clean.
		_ = w.f.Truncate(w.size)
		_, _ = w.f.Seek(w.size, io.SeekStart)
		return &opError{op: "append", err: err}
	}
	w.size += int64(n)
	_ = w.f.Sync() // the line is written; a failed sync must not make the caller retry it
	return nil
}

func (w *Writer) rotate() error {
	cur := filepath.Join(w.dir, FileName)
	if err := w.f.Close(); err != nil {
		return err
	}
	if err := os.Rename(cur, filepath.Join(w.dir, RotatedName)); err != nil {
		return err
	}
	f, err := os.OpenFile(cur, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	w.f, w.size = f, 0
	return nil
}

// Close closes the file.
func (w *Writer) Close() error { return w.f.Close() }

// opError names the failing step for the feed's log.
type opError struct {
	op  string
	err error
}

func (e *opError) Error() string { return e.op + ": " + e.err.Error() }
func (e *opError) Unwrap() error { return e.err }
