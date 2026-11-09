//go:build !unix

package watcher

import "os"

// fileInode is not available on this platform; rotation is detected only by
// truncation (file shorter than the stored offset).
func fileInode(info os.FileInfo) uint64 {
	return 0
}
