package hoststat

import "golang.org/x/sys/unix"

func fsidOf(st unix.Statfs_t) uint64 {
	return uint64(uint32(st.Fsid.Val[0]))<<32 | uint64(uint32(st.Fsid.Val[1]))
}
