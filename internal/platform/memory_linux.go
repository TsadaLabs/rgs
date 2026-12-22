//go:build linux

package platform

import "syscall"

// Leave address space for the Go heap reservation. The lower GOMEMLIMIT
// controls normal collection while this kernel limit bounds runaway inputs.
func limitMemory() error {
	return syscall.Setrlimit(syscall.RLIMIT_AS, &syscall.Rlimit{Cur: 2 << 30, Max: 2 << 30})
}
