//go:build unix

package pii

import "golang.org/x/sys/unix"

func mlock(b []byte)   { _ = unix.Mlock(b) }
func munlock(b []byte) { _ = unix.Munlock(b) }
