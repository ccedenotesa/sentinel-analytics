//go:build unix

package watcher

import (
	"os"
	"syscall"
)

// fileInode returns the inode of the file, used to detect log rotation.
func fileInode(info os.FileInfo) uint64 {
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		return uint64(st.Ino)
	}
	return 0
}
