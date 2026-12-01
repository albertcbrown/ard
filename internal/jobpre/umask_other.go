//go:build !unix

package jobpre

import "io/fs"

func syscallUmask(int) {}

func ownedByMe(fs.FileInfo) bool { return true }
