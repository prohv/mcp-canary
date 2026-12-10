//go:build !unix

package pii

func mlock([]byte)   {}
func munlock([]byte) {}
