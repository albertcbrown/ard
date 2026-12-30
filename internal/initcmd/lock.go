package initcmd

import (
	"slices"

	"github.com/albertcbrown/ard/internal/starterdrift"
)

// LockPath is where ard init records the starter hash of every starter file it wrote or found unchanged.
const LockPath = starterdrift.LockPath

// Lock maps each starter file ard init has written to the sha256 of the
// content it wrote. It lives in internal/starterdrift, which the read-only
// drift check shares.
type Lock = starterdrift.Lock

// ParseLock reads a lock from main; see starterdrift.ParseLock.
var ParseLock = starterdrift.ParseLock

func hashOf(b []byte) string { return starterdrift.HashOf(b) }

// sameFiles reports whether both locks record the same files, ignoring the
// version, so a version bump alone never causes a write.
func sameFiles(l, o Lock) bool {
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
		case actCreate, actUpdate, actReplace:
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
