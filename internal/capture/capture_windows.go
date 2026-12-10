//go:build windows

package capture

import (
	"context"
	"fmt"
	"image"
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
	if opts.Close {
		defer closeWindow(hwnd)
	}
	if err := sleep(ctx, opts.Delay); err != nil {
		return nil, nil, err
	}
	first, err := printWindow(hwnd)
	if err != nil || opts.Again <= 0 {
		return first, nil, err
	}
	if err := sleep(ctx, opts.Again); err != nil {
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
