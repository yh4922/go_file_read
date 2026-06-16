//go:build windows

package frp

import "os"

// gracefulSignal returns nil on Windows: there is no SIGTERM equivalent that a
// console app will reliably handle, so the caller falls back to Kill.
func gracefulSignal() os.Signal {
	return nil
}
