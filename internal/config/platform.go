package config

import "runtime"

// isWindows is true when building for Windows. It lets us pick
// platform-appropriate defaults (e.g. the frpc binary name) without paying a
// runtime check on every call.
const isWindows = runtime.GOOS == "windows"

// frpcDefaultBin returns the platform-appropriate default frpc binary path.
// Windows uses a .exe suffix; Linux/macOS do not.
func frpcDefaultBin() string {
	if isWindows {
		return "bin/frpc.exe"
	}
	return "bin/frpc"
}
