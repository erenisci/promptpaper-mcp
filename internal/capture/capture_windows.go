//go:build windows

package capture

import (
	"context"
	"fmt"
	"image"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32 = syscall.NewLazyDLL("user32.dll")
	gdi32  = syscall.NewLazyDLL("gdi32.dll")

	procFindWindowW   = user32.NewProc("FindWindowW")
	procGetClientRect = user32.NewProc("GetClientRect")
	procGetDC         = user32.NewProc("GetDC")
	procReleaseDC     = user32.NewProc("ReleaseDC")
	procPrintWindow   = user32.NewProc("PrintWindow")
	procSetWindowPos  = user32.NewProc("SetWindowPos")
	procGetSysMetrics = user32.NewProc("GetSystemMetrics")
	procPostMessageW  = user32.NewProc("PostMessageW")
	procIsWindow      = user32.NewProc("IsWindow")
	procGetForeground = user32.NewProc("GetForegroundWindow")
	procSetForeground = user32.NewProc("SetForegroundWindow")
	procThreadOfWnd   = user32.NewProc("GetWindowThreadProcessId")
	procAttachInput   = user32.NewProc("AttachThreadInput")
	procCurrentThread = kernel32.NewProc("GetCurrentThreadId")

	procCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	procCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	procSelectObject           = gdi32.NewProc("SelectObject")
	procGetDIBits              = gdi32.NewProc("GetDIBits")
	procDeleteObject           = gdi32.NewProc("DeleteObject")
	procDeleteDC               = gdi32.NewProc("DeleteDC")
)

const (
	pwClientOnly         = 0x1
	pwRenderFullContent  = 0x2 // needed for GPU-rendered windows (WE renders with D3D)
	dibRGBColors         = 0
	biRGB                = 0
	swpNoSize            = 0x0001
	swpNoZOrder          = 0x0004
	swpNoActivate        = 0x0010
	smXVirtualScreen     = 76
	wmClose              = 0x0010
	offscreenMargin      = 200
	drawnPoll            = 500 * time.Millisecond
	maxSettle            = 3 * time.Second
	closeTimeout         = 3 * time.Second
	pollInterval         = 50 * time.Millisecond
	defaultWindowTimeout = 10 * time.Second
)

type rect struct{ Left, Top, Right, Bottom int32 }

type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

// bitmapInfo is BITMAPINFO with room for the (unused) color table.
type bitmapInfo struct {
	Header bitmapInfoHeader
	Colors [1]uint32
}

// Window waits for a top-level window with the given title, then captures
// its client area with PrintWindow. With opts.Again it also returns a second
// frame taken that much later; otherwise the second image is nil.
func Window(ctx context.Context, opts Options) (*image.RGBA, *image.RGBA, error) {
	hwnd, err := waitForWindow(ctx, opts)
	if err != nil {
		return nil, nil, err
	}
	if opts.Offscreen {
		moveOffscreen(hwnd)
	}
	weProcess := processOf(hwnd)
	giveFocus(opts.GiveBack, weProcess)
	mute := func() {}
	var m *muter
	if dir := windowFolder(hwnd); !opts.MuteSince.IsZero() && dir != "" {
		m = newMuter(dir, opts.MuteSince)
		mute = m.mute
	}
	if opts.Close {
		defer func() {
			closeWindow(hwnd)
			giveFocus(opts.GiveBack, weProcess)
			if m != nil {
				m.restore()
			}
		}()
	}
	if err := waitMuting(ctx, opts.Delay, mute); err != nil {
		return nil, nil, err
	}
	first, err := printWindow(hwnd)
	late := false
	for waited := time.Duration(0); err == nil && waited < opts.UntilDrawn && Contrast(first) < BlankThreshold; waited += drawnPoll {
		if err := waitMuting(ctx, drawnPoll, mute); err != nil {
			return nil, nil, err
		}
		first, err = printWindow(hwnd)
		late = true
	}
	if late && err == nil && Contrast(first) >= BlankThreshold {
		// it has only just started drawing: effects still fade in, which a
		// motion map would read as motion
		if err := waitMuting(ctx, min(opts.Delay, maxSettle), mute); err != nil {
			return nil, nil, err
		}
		first, err = printWindow(hwnd)
	}
	if err != nil || opts.Again <= 0 {
		return first, nil, err
	}
	if err := waitMuting(ctx, opts.Again, mute); err != nil {
		return nil, nil, err
	}
	second, err := printWindow(hwnd)
	return first, second, err
}

func sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// waitMuting waits d, muting the preview's sound now and every 250 ms, as
// its renderer may start playing at any point.
func waitMuting(ctx context.Context, d time.Duration, mute func()) error {
	mute()
	for d > 0 {
		step := min(d, 250*time.Millisecond)
		if err := sleep(ctx, step); err != nil {
			return err
		}
		d -= step
		mute()
	}
	return nil
}

func waitForWindow(ctx context.Context, opts Options) (uintptr, error) {
	title, err := syscall.UTF16PtrFromString(opts.Title)
	if err != nil {
		return 0, err
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = defaultWindowTimeout
	}
	deadline := time.Now().Add(timeout)
	for {
		hwnd, _, _ := procFindWindowW.Call(0, uintptr(unsafe.Pointer(title)))
		if hwnd != 0 {
			return hwnd, nil
		}
		if time.Now().After(deadline) {
			return 0, fmt.Errorf("%w: %q did not appear within %s", ErrWindowNotFound, opts.Title, timeout)
		}
		select {
		case <-time.After(pollInterval):
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}
}

// moveOffscreen parks the window left of the virtual desktop so it does not
// cover the user's work. The size is kept, so the capture is still full size.
func moveOffscreen(hwnd uintptr) {
	var r rect
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	left, _, _ := procGetSysMetrics.Call(smXVirtualScreen)
	x := int32(left) - (r.Right - r.Left) - offscreenMargin
	procSetWindowPos.Call(hwnd, 0, uintptr(x), 0, 0, 0, swpNoSize|swpNoZOrder|swpNoActivate)
}

// Foreground returns the window in front now, to hand focus back to later.
func Foreground() uintptr {
	h, _, _ := procGetForeground.Call()
	return h
}

func processOf(hwnd uintptr) uint32 {
	var pid uint32
	procThreadOfWnd.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	return pid
}

// giveFocus brings back the window that was in front, but only while
// Wallpaper Engine (process weProcess) or nobody holds the focus: a window
// the user switched to in the meantime keeps it. Windows lets only the
// foreground thread change the foreground, so this thread joins its input
// queue for the call.
func giveFocus(prev uintptr, weProcess uint32) {
	if prev == 0 {
		return
	}
	if ok, _, _ := procIsWindow.Call(prev); ok == 0 {
		return
	}
	fg, _, _ := procGetForeground.Call()
	if fg == prev || (fg != 0 && processOf(fg) != weProcess) {
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	self, _, _ := procCurrentThread.Call()
	other, _, _ := procThreadOfWnd.Call(fg, 0)
	if fg != 0 && other != 0 && other != self {
		procAttachInput.Call(self, other, 1)
		defer procAttachInput.Call(self, other, 0)
	}
	procSetForeground.Call(prev)
}

// closeWindow asks the window to close and waits briefly until it is gone.
func closeWindow(hwnd uintptr) {
	procPostMessageW.Call(hwnd, wmClose, 0, 0)
	deadline := time.Now().Add(closeTimeout)
	for time.Now().Before(deadline) {
		if ok, _, _ := procIsWindow.Call(hwnd); ok == 0 {
			return
		}
		time.Sleep(pollInterval)
	}
}

// Close closes the top-level window with the title, if there is one,
// and reports whether a window was found.
func Close(title string) bool {
	hwnd := findWindow(title)
	if hwnd == 0 {
		return false
	}
	closeWindow(hwnd)
	return true
}

// IsOpen reports whether a top-level window with the title exists.
func IsOpen(title string) bool { return findWindow(title) != 0 }

func findWindow(title string) uintptr {
	t, err := syscall.UTF16PtrFromString(title)
	if err != nil {
		return 0
	}
	hwnd, _, _ := procFindWindowW.Call(0, uintptr(unsafe.Pointer(t)))
	return hwnd
}

func printWindow(hwnd uintptr) (*image.RGBA, error) {
	var r rect
	if ok, _, err := procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r))); ok == 0 {
		return nil, fmt.Errorf("GetClientRect: %w", err)
	}
	w, h := int(r.Right-r.Left), int(r.Bottom-r.Top)
	if w <= 0 || h <= 0 {
		return nil, fmt.Errorf("window has an empty client area (%dx%d); is it minimized?", w, h)
	}

	screen, _, _ := procGetDC.Call(0)
	if screen == 0 {
		return nil, fmt.Errorf("GetDC failed")
	}
	defer procReleaseDC.Call(0, screen)

	mem, _, _ := procCreateCompatibleDC.Call(screen)
	if mem == 0 {
		return nil, fmt.Errorf("CreateCompatibleDC failed")
	}
	defer procDeleteDC.Call(mem)

	bmp, _, _ := procCreateCompatibleBitmap.Call(screen, uintptr(w), uintptr(h))
	if bmp == 0 {
		return nil, fmt.Errorf("CreateCompatibleBitmap failed")
	}
	defer procDeleteObject.Call(bmp)

	old, _, _ := procSelectObject.Call(mem, bmp)
	defer procSelectObject.Call(mem, old)

	if ok, _, err := procPrintWindow.Call(hwnd, mem, pwClientOnly|pwRenderFullContent); ok == 0 {
		return nil, fmt.Errorf("PrintWindow: %w", err)
	}

	bi := bitmapInfo{Header: bitmapInfoHeader{
		Width:       int32(w),
		Height:      -int32(h), // negative height asks for top-down rows
		Planes:      1,
		BitCount:    32,
		Compression: biRGB,
	}}
	bi.Header.Size = uint32(unsafe.Sizeof(bi.Header))
	buf := make([]byte, w*h*4)
	lines, _, err := procGetDIBits.Call(mem, bmp, 0, uintptr(h),
		uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&bi)), dibRGBColors)
	if int(lines) != h {
		return nil, fmt.Errorf("GetDIBits copied %d of %d rows: %v", lines, h, err)
	}
	return fromBGRA(buf, w, h)
}
