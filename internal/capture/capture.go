// Package capture grabs the pixels of a window so Claude can see the
// wallpaper it built. The Win32 part lives in capture_windows.go; the
// pixel helpers here are plain Go and testable on any OS.
package capture

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"math"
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

// BlankThreshold is the luminance standard deviation below which a frame
// counts as blank. Calibrated on real captures: a page that failed to draw
// (background plus faint texture) measured 0.5, the sparsest real wallpaper 7.9.
const BlankThreshold = 2.0

// Contrast returns the standard deviation of luminance (0-255) over the
// image, sampled on every second pixel in both directions.
func Contrast(img *image.RGBA) float64 {
	var sum, sq, n float64
	b := img.Rect
	for y := b.Min.Y; y < b.Max.Y; y += 2 {
		row := img.Pix[(y-b.Min.Y)*img.Stride:]
		for x := 0; x < b.Dx(); x += 2 {
			p := row[x*4 : x*4+3]
			l := 0.2126*float64(p[0]) + 0.7152*float64(p[1]) + 0.0722*float64(p[2])
			sum += l
			sq += l * l
			n++
		}
	}
	if n == 0 {
		return 0
	}
	mean := sum / n
	return math.Sqrt(math.Max(0, sq/n-mean*mean))
}

// IsBlank reports whether the frame is (nearly) a single flat color, which
// usually means the page had not rendered yet or a script failed.
func IsBlank(img *image.RGBA) bool {
	return Contrast(img) < BlankThreshold
}

// EncodeJPEG encodes an image as JPEG, used for Wallpaper Engine preview images.
func EncodeJPEG(img image.Image, quality int) ([]byte, error) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// EncodePNG encodes an image as PNG with default compression.
func EncodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
