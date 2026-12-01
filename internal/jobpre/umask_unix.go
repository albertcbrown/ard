//go:build unix

package jobpre

import (
	"io/fs"
	"os"
	"syscall"
)

func syscallUmask(m int) { syscall.Umask(m) }

// ownedByMe reports whether this process's effective uid owns fi.
func ownedByMe(fi fs.FileInfo) bool {
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && int(st.Uid) == os.Geteuid()
}
