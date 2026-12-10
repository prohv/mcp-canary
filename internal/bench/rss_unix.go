//go:build unix

package bench

import "syscall"

// PeakRSSBytes returns the process maximum resident set size in bytes.
func PeakRSSBytes() uint64 {
	var ru syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &ru); err != nil {
		return 0
	}
	// On Linux, Maxrss is in KiB.
	return uint64(ru.Maxrss) * 1024
}
