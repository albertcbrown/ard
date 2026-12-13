package initcmd

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"slices"
	"sort"

	"gopkg.in/yaml.v3"

	"github.com/albertcbrown/ard/internal/committer"
)

// LockPath is where ard init records the starter hash of every starter file it wrote or found unchanged.
const LockPath = ".ard/ard-init.lock"

var sha256Re = regexp.MustCompile(`^[0-9a-f]{64}$`)

// Lock maps each starter file ard init has written to the sha256 of the
// content it wrote, and records the ard version that wrote it.
type Lock struct {
	Version string            `yaml:"version"`
	Files   map[string]string `yaml:"files"`
}

func hashOf(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// ParseLock reads a lock from main. The file is untrusted and may have been
// edited by hand, so it never fails: unreadable YAML gives an empty Lock, and
// each bad entry is dropped (its file then counts as edited). The warnings say
// what was ignored.
func ParseLock(data []byte) (Lock, []string) {
	l := Lock{Files: map[string]string{}}
	if len(data) == 0 {
		return l, nil
	}
	var raw struct {
		Version any `yaml:"version"`
		Files   any `yaml:"files"`
	}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return l, []string{LockPath + " is not valid YAML; every starter file counts as edited"}
	}
	var warns []string
	if v, ok := raw.Version.(string); ok {
		l.Version = v
	} else if raw.Version != nil {
		warns = append(warns, LockPath+": version is not a string; ignored")
	}
	switch m := raw.Files.(type) {
	case nil:
	case map[string]any:
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			s, ok := m[k].(string)
			if !ok || !sha256Re.MatchString(s) || k == GitignorePath || committer.CheckInitPath(k) != nil {
				warns = append(warns, fmt.Sprintf("%s: ignoring entry %q", LockPath, k))
				continue
			}
			l.Files[k] = s
		}
	default:
		warns = append(warns, LockPath+": files is not a mapping; ignored")
	}
	return l, warns
}

// Marshal renders the lock with sorted keys.
func (l Lock) Marshal() ([]byte, error) {
	files := l.Files
	if files == nil {
		files = map[string]string{}
	}
	out, err := yaml.Marshal(Lock{Version: l.Version, Files: files})
	if err != nil {
		return nil, fmt.Errorf("encode %s: %w", LockPath, err)
	}
	return append([]byte("# Written by ard init: sha256 of each starter file it wrote. Do not edit.\n"), out...), nil
}

// sameFiles reports whether both locks record the same files, ignoring the
// version, so a version bump alone never causes a write.
func (l Lock) sameFiles(o Lock) bool {
	if len(l.Files) != len(o.Files) {
		return false
	}
	for k, v := range l.Files {
		if w, ok := o.Files[k]; !ok || w != v {
			return false
		}
	}
	return true
}

// withLock returns old updated with the starter hash of each created,
// updated or unchanged (identical to the starter) file. Context docs are
// create-if-absent and get an entry only when created. Entries for other
// files, including edited ones, are kept as they were.
func withLock(old Lock, ops []op, version string) Lock {
	n := Lock{Version: old.Version, Files: map[string]string{}}
	for k, v := range old.Files {
		n.Files[k] = v
	}
	ctx := ContextPaths()
	for _, o := range ops {
		switch o.Act {
		case actCreate, actUpdate:
			n.Files[o.File.Path] = hashOf(o.File.Data)
		case actUnchanged:
			if !slices.Contains(ctx, o.File.Path) {
				n.Files[o.File.Path] = hashOf(o.File.Data)
			}
		}
	}
	n.Version = version
	return n
}
