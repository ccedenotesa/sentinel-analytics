//go:build !unix

package main

// restrictUmask is a no-op where umask does not exist.
func restrictUmask() {}
