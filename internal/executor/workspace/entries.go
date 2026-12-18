package workspace

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/albertcbrown/ard/internal/executor"
)

const crockford = "0123456789ABCDEFGHJKMNPQRSTVWXYZabcdefghjkmnpqrstvwxyz"

// IsULID reports whether s is a 26-character Crockford base32 job ID.
func IsULID(s string) bool {
	if len(s) != 26 {
		return false
	}
	for _, r := range s {
		if !strings.ContainsRune(crockford, r) {
			return false
		}
	}
	return true
}

// JobSuffix reports whether rest is ".home", t<n> / f<n>, or t<n>.home /
// f<n>.home: a worker's test and fix steps run as jobs <id>t<n> and <id>f<n>,
// each with its own home directory.
func JobSuffix(rest string) bool {
	if rest == ".home" {
		return true
	}
	rest = strings.TrimSuffix(rest, ".home")
	if len(rest) > 1 && (rest[0] == 't' || rest[0] == 'f') {
		for _, r := range rest[1:] {
			if r < '0' || r > '9' {
				return false
			}
		}
		return true
	}
	return false
}

// OwnEntry reports whether name belongs to job id (covers non-ULID test IDs).
func OwnEntry(name, id string) bool {
	if id == "" || !strings.HasPrefix(name, id) {
		return false
	}
	return name == id || JobSuffix(name[len(id):])
}

// EntryJobID returns the job ID a work-directory entry name belongs to:
// <ulid>, <ulid>.home, <ulid>t<n>, <ulid>f<n> or either with .home.
func EntryJobID(name string) (string, bool) {
	if IsULID(name) {
		return name, true
	}
	if len(name) <= 26 || !IsULID(name[:26]) || !JobSuffix(name[26:]) {
		return "", false
	}
	return name[:26], true
}

// WorkEntries lists every entry of every <root>/work/<owner>/<repo> directory.
func (w *Workspace) WorkEntries(context.Context) ([]executor.WorkEntry, error) {
	var out []executor.WorkEntry
	owners, err := os.ReadDir(filepath.Join(w.root, "work"))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	for _, o := range owners {
		if !o.IsDir() {
			continue
		}
		repos, err := os.ReadDir(filepath.Join(w.root, "work", o.Name()))
		if err != nil {
			continue
		}
		for _, r := range repos {
			if !r.IsDir() {
				continue
			}
			dir := filepath.Join(w.root, "work", o.Name(), r.Name())
			ents, err := os.ReadDir(dir)
			if err != nil {
				continue
			}
			for _, e := range ents {
				st, err := e.Info()
				if err != nil {
					continue
				}
				out = append(out, executor.WorkEntry{Name: e.Name(), Path: filepath.Join(dir, e.Name()), ModTime: st.ModTime()})
			}
		}
	}
	return out, nil
}

// RemoveWorkEntry removes one entry returned by WorkEntries, making it
// writable first. Symlinks are removed as links.
func (w *Workspace) RemoveWorkEntry(_ context.Context, e executor.WorkEntry) error {
	if filepath.Base(e.Path) != e.Name || !strings.HasPrefix(e.Path, filepath.Join(w.root, "work")+string(filepath.Separator)) {
		return errors.New("workspace: entry outside the work directory: " + e.Path)
	}
	return RemoveAllWritable(e.Path)
}

// RemoveJobEntries removes every work-directory entry of jobID in any repo:
// its worktree, its home and its step jobs' worktrees and homes. It finds them
// by name, so it works without a stored handle.
func (w *Workspace) RemoveJobEntries(ctx context.Context, jobID string) error {
	if jobID == "" {
		return nil
	}
	ents, err := w.WorkEntries(ctx)
	if err != nil {
		return err
	}
	var errs []error
	for _, e := range ents {
		if !OwnEntry(e.Name, jobID) {
			continue
		}
		if err := w.RemoveWorkEntry(ctx, e); err != nil {
			w.log.Error("executor.cleanup_failed", "job", jobID, "path", e.Path, "error", err)
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
