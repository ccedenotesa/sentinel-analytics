//go:build unix

package main

import "syscall"

// restrictUmask makes every file the backend creates (SQLite DB, -wal, -shm)
// readable only by its owner: the DB holds personal data (LOPDP).
func restrictUmask() {
	syscall.Umask(0o077)
}
