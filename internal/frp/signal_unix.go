//go:build !windows

package frp

import (
	"os"
	"syscall"
)

// gracefulSignal returns SIGTERM on unix-like systems (Linux, macOS, BSD).
// nil on Windows — see signal_windows.go.
func gracefulSignal() os.Signal {
	return syscall.SIGTERM
}
