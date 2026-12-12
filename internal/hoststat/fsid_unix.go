//go:build unix

package hoststat

import "golang.org/x/sys/unix"

// fsidFor returns the filesystem id of path, or 0 when it cannot be read.
func fsidFor(path string) uint64 {
	var st unix.Statfs_t
	if unix.Statfs(path, &st) != nil {
		return 0
	}
	return uint64(uint32(st.Fsid.Val[0]))<<32 | uint64(uint32(st.Fsid.Val[1]))
}
