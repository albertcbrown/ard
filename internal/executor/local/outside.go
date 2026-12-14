package local

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/albertcbrown/ard/internal/executor"
)

const crockford = "0123456789ABCDEFGHJKMNPQRSTVWXYZabcdefghjkmnpqrstvwxyz"

// isULID reports whether s is a 26-character Crockford base32 job ID.
func isULID(s string) bool {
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

// isJobEntry reports whether name is something the executor itself puts in
// the shared work directory: <ulid>, <ulid>.home, <ulid>t<n>, <ulid>f<n> or
// lanes.
func isJobEntry(name string) bool {
	if name == "lanes" {
		return true
	}
	if isULID(name) {
		return true
	}
	if len(name) <= 26 || !isULID(name[:26]) {
		return false
	}
	return jobSuffix(name[26:])
}

// jobSuffix reports whether rest is ".home", t<n> / f<n>, or t<n>.home /
// f<n>.home: a worker's test and fix steps run as jobs <id>t<n> and <id>f<n>,
// each with its own home directory.
func jobSuffix(rest string) bool {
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

// ownEntry reports whether name belongs to job id (covers non-ULID test IDs).
func ownEntry(name, id string) bool {
	if id == "" || !strings.HasPrefix(name, id) {
		return false
	}
	return name == id || jobSuffix(name[len(id):])
}

// strayNames lists the entries of dir that no job owns.
func strayNames(dir, jobID string) map[string]struct{} {
	out := map[string]struct{}{}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return out
	}
	for _, e := range ents {
		if !isJobEntry(e.Name()) && !ownEntry(e.Name(), jobID) {
			out[e.Name()] = struct{}{}
		}
	}
	return out
}

// snapshotWorkDir records the non-job entries of the shared work directory
// before a host job starts. Docker jobs cannot reach it, so they get nil.
func (l *Local) snapshotWorkDir(h executor.Handle) map[string]struct{} {
	if h.Kind != "host" {
		return nil
	}
	return strayNames(filepath.Dir(h.Worktree), h.JobID)
}

// outsideWrites finds, logs and removes entries that appeared in the work
// directory during the job and are not job directories. A stray left by a
// concurrent job may be attributed to this one; it is a real stray either
// way. Nothing is followed: symlinks are removed as links.
// mtimeSlack allows for file systems that stamp times from a coarse clock:
// on Linux an entry made just after Start can carry an mtime a few
// milliseconds before h.StartedAt. The before snapshot is the real guard; the
// mtime check only skips entries that are clearly older than the job.
const mtimeSlack = 2 * time.Second

func (l *Local) outsideWrites(h executor.Handle, before map[string]struct{}) []string {
	if h.Kind != "host" || before == nil {
		return nil
	}
	dir := filepath.Dir(h.Worktree)
	var found []string
	for name := range strayNames(dir, h.JobID) {
		if _, ok := before[name]; ok {
			continue
		}
		p := filepath.Join(dir, name)
		if filepath.Dir(p) != dir {
			continue
		}
		fi, err := os.Lstat(p)
		if err != nil || (!h.StartedAt.IsZero() && fi.ModTime().Before(h.StartedAt.Add(-mtimeSlack))) {
			continue
		}
		found = append(found, p)
	}
	if len(found) == 0 {
		return nil
	}
	sort.Strings(found)
	removed := true
	for _, p := range found {
		if err := os.RemoveAll(p); err != nil {
			removed = false
		}
	}
	l.log.Warn("executor.outside_write", "job", h.JobID, "paths", found, "removed", removed)
	return found
}
