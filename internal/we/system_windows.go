package we

import (
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

// Running reports whether a Wallpaper Engine process is running.
func Running() bool {
	snap, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false
	}
	defer syscall.CloseHandle(snap)
	var e syscall.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = syscall.Process32First(snap, &e); err == nil; err = syscall.Process32Next(snap, &e) {
		if isEngineExe(syscall.UTF16ToString(e.ExeFile[:])) {
			return true
		}
	}
	return false
}

var (
	user32              = syscall.NewLazyDLL("user32.dll")
	getSystemMetrics    = user32.NewProc("GetSystemMetrics")
	enumDisplayMonitors = user32.NewProc("EnumDisplayMonitors")
)

// LargestScreen returns the size in pixels of the largest connected
// monitor, or 0, 0 if unknown.
func LargestScreen() (int, int) {
	var bw, bh int
	cb := syscall.NewCallback(func(_, _ uintptr, r *[4]int32, _ uintptr) uintptr {
		w, h := int(r[2]-r[0]), int(r[3]-r[1])
		if w*h > bw*bh {
			bw, bh = w, h
		}
		return 1
	})
	enumDisplayMonitors.Call(0, 0, cb, 0)
	return bw, bh
}

// Monitors returns the number of connected monitors, 0 if unknown.
func Monitors() int {
	const smCMonitors = 80
	n, _, _ := getSystemMetrics.Call(smCMonitors)
	return int(n)
}

func isEngineExe(name string) bool {
	name = strings.ToLower(name)
	return name == "wallpaper64.exe" || name == "wallpaper32.exe"
}

// steamRoot returns Steam's install folder, "" if unknown.
func steamRoot() string {
	return filepath.FromSlash(userRegistry(`Software\Valve\Steam`, "SteamPath"))
}

// userRegistry returns a text value below HKEY_CURRENT_USER, "" if there is
// none. It asks Windows itself: almost every tool call needs one, and starting
// reg.exe each time is slower and depends on another process.
func userRegistry(key, value string) string {
	k, err := syscall.UTF16PtrFromString(key)
	if err != nil {
		return ""
	}
	v, err := syscall.UTF16PtrFromString(value)
	if err != nil {
		return ""
	}
	var h syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, k, 0, syscall.KEY_READ, &h) != nil {
		return ""
	}
	defer syscall.RegCloseKey(h)
	var kind uint32
	buf := make([]uint16, 1024)
	size := uint32(len(buf) * 2)
	if syscall.RegQueryValueEx(h, v, nil, &kind, (*byte)(unsafe.Pointer(&buf[0])), &size) != nil || kind != syscall.REG_SZ {
		return ""
	}
	return syscall.UTF16ToString(buf[:size/2])
}
