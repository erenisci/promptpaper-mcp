// Package capture grabs the pixels of a window so Claude can see the
// wallpaper it built. The Win32 part lives in capture_windows.go; the
// pixel helpers here are plain Go and testable on any OS.
package capture

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"time"
)

// ErrUnsupported is returned on platforms without a window capture backend.
var ErrUnsupported = errors.New("window capture is only supported on Windows")

// ErrWindowNotFound is returned when no window with the title shows up in time.
var ErrWindowNotFound = errors.New("window not found")

// Options controls a capture.
type Options struct {
	Title   string        // exact window title to look for
	Timeout time.Duration // how long to wait for the window to appear
	Delay   time.Duration // extra wait after it appears, so the page can render

	// Offscreen moves the window outside the visible desktop as soon as it
	// appears, so it does not cover the user's work while rendering.
	Offscreen bool
	// Close closes the window after the capture.
	Close bool
}

// fromBGRA converts a top-down 32-bit BGRA buffer (what GetDIBits returns)
// into an opaque RGBA image. Alpha from GDI is undefined, so it is forced to 255.
func fromBGRA(buf []byte, w, h int) (*image.RGBA, error) {
	if w <= 0 || h <= 0 || len(buf) < w*h*4 {
		return nil, errors.New("bitmap buffer does not match its size")
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < w*h*4; i += 4 {
		img.Pix[i+0] = buf[i+2]
		img.Pix[i+1] = buf[i+1]
		img.Pix[i+2] = buf[i+0]
		img.Pix[i+3] = 255
	}
	return img, nil
}

// IsBlank reports whether every pixel has the same color. A blank frame
// usually means the page had not rendered yet or the capture failed.
func IsBlank(img *image.RGBA) bool {
	p := img.Pix
	if len(p) < 4 {
		return true
	}
	for i := 4; i < len(p); i += 4 {
		if p[i] != p[0] || p[i+1] != p[1] || p[i+2] != p[2] {
			return false
		}
	}
	return true
}

// EncodePNG encodes an image as PNG with default compression.
func EncodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
