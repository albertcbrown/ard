package local

import (
	"os"
	"path/filepath"
	"strings"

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
	rest := name[26:]
	if rest == ".home" {
		return true
	}
	if (rest[0] == 't' || rest[0] == 'f') && len(rest) > 1 {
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
func ownEntry(name, id string) bool { return id != "" && strings.HasPrefix(name, id) }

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
		if err != nil || (!h.StartedAt.IsZero() && fi.ModTime().Before(h.StartedAt)) {
			continue
		}
		found = append(found, p)
	}
	if len(found) == 0 {
		return nil
	}
	sortStrings(found)
	removed := true
	for _, p := range found {
		if err := os.RemoveAll(p); err != nil {
			removed = false
		}
	}
	l.log.Warn("executor.outside_write", "job", h.JobID, "paths", found, "removed", removed)
	return found
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}
