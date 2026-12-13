//go:build windows

package capture

import (
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// Muting the preview: Wallpaper Engine plays a web wallpaper's sound from a
// renderer process it starts for that window. Every audio session in the
// Windows mixer whose process lives in the Wallpaper Engine folder and was
// started after the capture began belongs to the preview; those are muted.
// The user's own wallpaper keeps its sound. The sessions end with the window.

var (
	ole32    = syscall.NewLazyDLL("ole32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	procCoInitializeEx   = ole32.NewProc("CoInitializeEx")
	procCoUninitialize   = ole32.NewProc("CoUninitialize")
	procCoCreateInstance = ole32.NewProc("CoCreateInstance")

	procOpenProcess        = kernel32.NewProc("OpenProcess")
	procCloseHandle        = kernel32.NewProc("CloseHandle")
	procGetProcessTimes    = kernel32.NewProc("GetProcessTimes")
	procQueryFullImageName = kernel32.NewProc("QueryFullProcessImageNameW")
)

type guid struct {
	Data1        uint32
	Data2, Data3 uint16
	Data4        [8]byte
}

var (
	clsidMMDeviceEnumerator  = guid{0xBCDE0395, 0xE52F, 0x467C, [8]byte{0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E}}
	iidIMMDeviceEnumerator   = guid{0xA95664D2, 0x9614, 0x4F35, [8]byte{0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6}}
	iidIAudioSessionManager2 = guid{0x77AA99A0, 0x1BD6, 0x484F, [8]byte{0x8B, 0xC7, 0x2C, 0x65, 0x4C, 0x9A, 0x9B, 0x6F}}
	iidIAudioSessionControl2 = guid{0xBFB7FF88, 0x7239, 0x4FC9, [8]byte{0x8F, 0xA2, 0x07, 0xC9, 0x50, 0xBE, 0x9C, 0x6D}}
	iidISimpleAudioVolume    = guid{0x87CE5498, 0x68D6, 0x44E5, [8]byte{0x92, 0x15, 0x6D, 0xA4, 0x7E, 0xF8, 0x83, 0xD8}}
)

const (
	clsctxAll         = 0x17
	eRender           = 0
	eMultimedia       = 1
	processQueryLimit = 0x1000

	// vtable slots
	vtQueryInterface   = 0
	vtRelease          = 2
	vtGetDefaultDevice = 4  // IMMDeviceEnumerator
	vtActivate         = 3  // IMMDevice
	vtGetSessionEnum   = 5  // IAudioSessionManager2
	vtGetCount         = 3  // IAudioSessionEnumerator
	vtGetSession       = 4  // IAudioSessionEnumerator
	vtGetProcessID     = 14 // IAudioSessionControl2
	vtSetMute          = 5  // ISimpleAudioVolume
	vtGetMute          = 6
)

// comCall calls method slot of the COM object obj and returns its HRESULT.
// Callers pass out-parameters as uintptr(unsafe.Pointer(&v)). Without
// uintptrescapes such a v may stay on the goroutine's stack, which can move
// before the call (the append below may grow it): COM then writes to the old
// address and v stays nil. The directive moves v to the heap, which does not
// move, as LazyProc.Call does for its arguments.
//
//go:uintptrescapes
func comCall(obj unsafe.Pointer, slot int, args ...uintptr) uintptr {
	vtbl := *(**[32]uintptr)(obj)
	r, _, _ := syscall.SyscallN(vtbl[slot], append([]uintptr{uintptr(obj)}, args...)...)
	return r
}

func release(obj unsafe.Pointer) {
	if obj != nil {
		comCall(obj, vtRelease)
	}
}

// processInfo returns a process's executable path and start time.
func processInfo(pid uint32) (string, time.Time, bool) {
	h, _, _ := procOpenProcess.Call(processQueryLimit, 0, uintptr(pid))
	if h == 0 {
		return "", time.Time{}, false
	}
	defer procCloseHandle.Call(h)
	var created, exited, kernel, user syscall.Filetime
	if ok, _, _ := procGetProcessTimes.Call(h, uintptr(unsafe.Pointer(&created)), uintptr(unsafe.Pointer(&exited)),
		uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&user))); ok == 0 {
		return "", time.Time{}, false
	}
	buf := make([]uint16, 1024)
	n := uint32(len(buf))
	if ok, _, _ := procQueryFullImageName.Call(h, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n))); ok == 0 {
		return "", time.Time{}, false
	}
	return syscall.UTF16ToString(buf[:n]), time.Unix(0, created.Nanoseconds()), true
}

// muter silences the preview's sound: sessions of processes under dir
// that started at or after since. Sessions the user had muted already are
// left alone, so restore never unmutes what the user silenced.
type muter struct {
	prefix string
	since  time.Time
	ours   map[uint32]bool // verdict per process, so each is looked up once
	muted  map[uint32]bool // processes this muter muted
}

func newMuter(dir string, since time.Time) *muter {
	return &muter{prefix: strings.ToLower(filepath.Clean(dir)) + string(filepath.Separator), since: since,
		ours: map[uint32]bool{}, muted: map[uint32]bool{}}
}

func (m *muter) mute() {
	eachSession(func(pid uint32, volume unsafe.Pointer) {
		ours, known := m.ours[pid]
		if !known {
			exe, started, ok := processInfo(pid)
			ours = ok && pid != 0 && !started.Before(m.since) && strings.HasPrefix(strings.ToLower(exe), m.prefix)
			m.ours[pid] = ours
		}
		if !ours {
			return
		}
		var on int32
		if comCall(volume, vtGetMute, uintptr(unsafe.Pointer(&on))) == 0 && on == 0 && comCall(volume, vtSetMute, 1, 0) == 0 {
			m.muted[pid] = true
		}
	})
}

// restore gives the sound back to muted processes that still run after
// the preview closed: on a cold start Wallpaper Engine itself and the
// user's own wallpapers start after the capture began and were muted too.
func (m *muter) restore() {
	if len(m.muted) == 0 {
		return
	}
	// the preview's own renderers end with its window; what still runs
	// after a second is Wallpaper Engine or the user's wallpapers
	alive := func() (n int) {
		for pid := range m.muted {
			if _, _, ok := processInfo(pid); ok {
				n++
			}
		}
		return n
	}
	for i := 0; i < 10 && alive() > 0; i++ {
		time.Sleep(100 * time.Millisecond)
	}
	eachSession(func(pid uint32, volume unsafe.Pointer) {
		if !m.muted[pid] {
			return
		}
		if _, _, alive := processInfo(pid); alive {
			comCall(volume, vtSetMute, 0, 0)
		}
	})
}

// eachSession calls fn with the process id and volume control of every
// audio session on the default output device.
func eachSession(fn func(pid uint32, volume unsafe.Pointer)) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if hr, _, _ := procCoInitializeEx.Call(0, 0); hr == 0 || hr == 1 { // S_OK or S_FALSE
		defer procCoUninitialize.Call()
	}
	var enum, device, manager, sessions unsafe.Pointer
	if hr, _, _ := procCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidMMDeviceEnumerator)), 0, clsctxAll,
		uintptr(unsafe.Pointer(&iidIMMDeviceEnumerator)), uintptr(unsafe.Pointer(&enum))); hr != 0 {
		return
	}
	defer release(enum)
	if comCall(enum, vtGetDefaultDevice, eRender, eMultimedia, uintptr(unsafe.Pointer(&device))) != 0 {
		return
	}
	defer release(device)
	if comCall(device, vtActivate, uintptr(unsafe.Pointer(&iidIAudioSessionManager2)), clsctxAll, 0, uintptr(unsafe.Pointer(&manager))) != 0 {
		return
	}
	defer release(manager)
	if comCall(manager, vtGetSessionEnum, uintptr(unsafe.Pointer(&sessions))) != 0 {
		return
	}
	defer release(sessions)
	var count int32
	comCall(sessions, vtGetCount, uintptr(unsafe.Pointer(&count)))
	for i := int32(0); i < count; i++ {
		var control, control2, volume unsafe.Pointer
		if comCall(sessions, vtGetSession, uintptr(i), uintptr(unsafe.Pointer(&control))) != 0 {
			continue
		}
		if comCall(control, vtQueryInterface, uintptr(unsafe.Pointer(&iidIAudioSessionControl2)), uintptr(unsafe.Pointer(&control2))) == 0 {
			var pid uint32
			comCall(control2, vtGetProcessID, uintptr(unsafe.Pointer(&pid)))
			if comCall(control, vtQueryInterface, uintptr(unsafe.Pointer(&iidISimpleAudioVolume)), uintptr(unsafe.Pointer(&volume))) == 0 {
				fn(pid, volume)
				release(volume)
			}
			release(control2)
		}
		release(control)
	}
}

// windowFolder returns the folder of the executable that owns the window.
func windowFolder(hwnd uintptr) string {
	exe, _, ok := processInfo(processOf(hwnd))
	if !ok {
		return ""
	}
	return filepath.Dir(exe)
}
